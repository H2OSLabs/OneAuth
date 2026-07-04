#!/usr/bin/env python3
"""
修复缺失的 Code Credentials

问题：通过 keycloak-migrate 或直接数据库迁移创建的用户可能缺少 code credentials，
导致无法使用手机验证码登录或找回密码。

此脚本会：
1. 查找所有有 phone 但没有 code credentials 的用户
2. 为这些用户创建 code credentials（以 phone 为 identifier）

使用方法：
    python fix-missing-code-credentials.py --dsn "postgres://user:pass@host:5432/oneauth_kratos"

    # 先预览不执行
    python fix-missing-code-credentials.py --dsn "..." --dry-run

    # 只修复特定用户
    python fix-missing-code-credentials.py --dsn "..." --identity-id "da65b936-fc31-47d1-837a-aed938ce1337"
"""

import argparse
import json
import sys
import uuid
from datetime import datetime

import psycopg2
import psycopg2.extras

def get_network_id(cursor):
    """获取网络 ID（单租户模式下只有一个）"""
    cursor.execute("SELECT id FROM networks LIMIT 1")
    row = cursor.fetchone()
    if not row:
        raise Exception("找不到网络 ID，请确认 Kratos 已正确初始化")
    return row[0]

def find_identities_missing_code_credentials(cursor, network_id, identity_id=None):
    """查找有 phone 但没有 code credentials 的用户"""

    if identity_id:
        # 查找特定用户
        query = """
            SELECT i.id, i.traits, i.schema_id
            FROM identities i
            WHERE i.nid = %s
              AND i.id = %s
              AND i.traits->>'phone' IS NOT NULL
              AND i.traits->>'phone' != ''
              AND NOT EXISTS (
                  SELECT 1 FROM identity_credentials ic
                  WHERE ic.identity_id = i.id
                    AND ic.identity_credential_type_id = (
                        SELECT id FROM identity_credential_types WHERE name = 'code'
                    )
              )
        """
        cursor.execute(query, (network_id, identity_id))
    else:
        # 查找所有缺失 code credentials 的用户
        query = """
            SELECT i.id, i.traits, i.schema_id
            FROM identities i
            WHERE i.nid = %s
              AND i.traits->>'phone' IS NOT NULL
              AND i.traits->>'phone' != ''
              AND NOT EXISTS (
                  SELECT 1 FROM identity_credentials ic
                  WHERE ic.identity_id = i.id
                    AND ic.identity_credential_type_id = (
                        SELECT id FROM identity_credential_types WHERE name = 'code'
                    )
              )
            ORDER BY i.created_at
        """
        cursor.execute(query, (network_id,))

    return cursor.fetchall()

def get_credential_type_id(cursor, type_name):
    """获取 credential type ID"""
    cursor.execute(
        "SELECT id FROM identity_credential_types WHERE name = %s",
        (type_name,)
    )
    row = cursor.fetchone()
    if not row:
        raise Exception(f"找不到 credential type: {type_name}")
    return row[0]

def create_code_credential(cursor, network_id, identity_id, phone, credential_type_id):
    """为用户创建 code credential"""

    credential_id = str(uuid.uuid4())
    now = datetime.utcnow()

    # Kratos code credential 的 config 格式
    # 注意：code credentials 不需要存储密码，只需要 identifiers
    config = {}

    # 插入 identity_credentials 表
    cursor.execute("""
        INSERT INTO identity_credentials (
            id,
            identity_id,
            nid,
            identity_credential_type_id,
            config,
            created_at,
            updated_at,
            version
        ) VALUES (
            %s, %s, %s, %s, %s, %s, %s, 0
        )
        RETURNING id
    """, (
        credential_id,
        identity_id,
        network_id,
        credential_type_id,
        json.dumps(config),
        now,
        now
    ))

    # 插入 identity_credential_identifiers 表
    identifier_id = str(uuid.uuid4())
    cursor.execute("""
        INSERT INTO identity_credential_identifiers (
            id,
            identity_credential_id,
            nid,
            identifier,
            created_at,
            updated_at,
            identity_credential_type_id
        ) VALUES (
            %s, %s, %s, %s, %s, %s, %s
        )
    """, (
        identifier_id,
        credential_id,
        network_id,
        phone,
        now,
        now,
        credential_type_id
    ))

    return credential_id

def main():
    parser = argparse.ArgumentParser(
        description='修复缺失的 Code Credentials',
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog=__doc__
    )
    parser.add_argument(
        '--dsn',
        required=True,
        help='Kratos PostgreSQL DSN (例如: postgres://user:pass@host:5432/oneauth_kratos)'
    )
    parser.add_argument(
        '--dry-run',
        action='store_true',
        help='只预览，不实际修改数据'
    )
    parser.add_argument(
        '--identity-id',
        help='只修复特定的 identity ID'
    )
    parser.add_argument(
        '--verbose',
        action='store_true',
        help='显示详细信息'
    )

    args = parser.parse_args()

    print("=" * 60)
    print("修复缺失的 Code Credentials")
    print("=" * 60)
    print(f"DSN: {args.dsn[:50]}...")
    print(f"模式: {'预览 (DRY RUN)' if args.dry_run else '正式执行'}")
    if args.identity_id:
        print(f"目标用户: {args.identity_id}")
    print("=" * 60)
    print()

    try:
        conn = psycopg2.connect(args.dsn)
        cursor = conn.cursor()

        # 获取网络 ID
        network_id = get_network_id(cursor)
        print(f"网络 ID: {network_id}")

        # 获取 code credential type ID
        code_type_id = get_credential_type_id(cursor, 'code')
        print(f"Code Credential Type ID: {code_type_id}")
        print()

        # 查找缺失 code credentials 的用户
        print("查找缺失 code credentials 的用户...")
        identities = find_identities_missing_code_credentials(
            cursor, network_id, args.identity_id
        )

        print(f"找到 {len(identities)} 个用户需要修复")
        print()

        if len(identities) == 0:
            print("没有需要修复的用户")
            return 0

        # 修复每个用户
        fixed_count = 0
        error_count = 0

        for identity_id, traits, schema_id in identities:
            phone = traits.get('phone', '')
            email = traits.get('email', '')

            print(f"[{fixed_count + error_count + 1}/{len(identities)}] "
                  f"ID: {identity_id}")
            print(f"    Phone: {phone}")
            print(f"    Email: {email}")

            if not phone:
                print(f"    ⚠️  跳过：没有 phone")
                error_count += 1
                continue

            try:
                if args.dry_run:
                    print(f"    [DRY RUN] 将创建 code credential: identifier={phone}")
                else:
                    cred_id = create_code_credential(
                        cursor, network_id, identity_id, phone, code_type_id
                    )
                    print(f"    ✅ 创建成功: credential_id={cred_id}")

                fixed_count += 1

            except Exception as e:
                print(f"    ❌ 失败: {e}")
                error_count += 1

        # 提交事务
        if not args.dry_run:
            conn.commit()
            print()
            print("事务已提交")

        # 打印统计
        print()
        print("=" * 60)
        print("统计")
        print("=" * 60)
        print(f"总计: {len(identities)}")
        print(f"成功: {fixed_count}")
        print(f"失败: {error_count}")

        if args.dry_run:
            print()
            print("⚠️  这是预览模式，数据未实际修改")
            print("   使用 --dry-run=false 或移除 --dry-run 进行正式执行")

        cursor.close()
        conn.close()

        return 0 if error_count == 0 else 1

    except Exception as e:
        print(f"❌ 执行失败: {e}")
        import traceback
        traceback.print_exc()
        return 1

if __name__ == '__main__':
    sys.exit(main())
