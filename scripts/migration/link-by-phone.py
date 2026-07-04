#!/usr/bin/env python3
"""
通过手机号关联 Backend 用户与 OneAuth (Kratos) 身份

策略: OneAuth → Backend（高性能）
1. 一次性从 Kratos 获取所有 Identities
2. 建立手机号索引（HashMap）
3. 遍历 Backend 用户，通过索引快速匹配
4. 批量更新 Backend 数据库

适合场景:
- 用户数据已从 Keycloak 迁移到 Kratos
- Backend 和 Kratos 都有手机号数据
- 生产环境有大量用户（10000+）

使用方法:
    pip install psycopg2-binary requests python-dotenv

    # 创建 .env 文件（参考 .env.link-by-phone.example）
    cp scripts/migration/.env.link-by-phone.example scripts/migration/.env.link-by-phone
    # 编辑 .env.link-by-phone 填入实际配置

    # 模拟运行
    python3 scripts/migration/link-by-phone.py --dry-run

    # 实际执行
    python3 scripts/migration/link-by-phone.py
"""

import os
import sys
import time
import json
import argparse
import re
from pathlib import Path
from typing import Dict, List, Optional, Tuple

# 加载 .env 文件（优先级：指定路径 > 脚本同目录 > 工作目录）
from dotenv import load_dotenv

def load_env_file():
    """加载 .env 配置文件"""
    script_dir = Path(__file__).parent
    env_paths = [
        script_dir / '.env.link-by-phone',       # 脚本目录下的专用配置
        script_dir / '.env',                      # 脚本目录下的通用配置
        Path.cwd() / '.env.link-by-phone',       # 工作目录下的专用配置
        Path.cwd() / '.env',                      # 工作目录下的通用配置
    ]

    for env_path in env_paths:
        if env_path.exists():
            load_dotenv(env_path)
            print(f'📄 已加载环境配置: {env_path}')
            return str(env_path)

    return None

# 在导入其他依赖前加载环境变量
ENV_FILE_LOADED = load_env_file()

import psycopg2
from psycopg2.extras import RealDictCursor
import requests


class LinkStats:
    """统计信息"""
    def __init__(self):
        self.total_kratos_identities = 0
        self.total_backend_users = 0
        self.already_linked = 0
        self.matched = 0
        self.not_matched = 0
        self.duplicate_phones = 0
        self.errors = 0


def normalize_phone(phone: Optional[str]) -> Optional[str]:
    """
    规范化手机号为统一格式（E.164）

    支持多种输入格式:
    - 13800138000 (中国11位)
    - 8613800138000 (带国家码)
    - +8613800138000 (E.164)
    - +1234567890 (其他国家)
    """
    if not phone:
        return None

    # 移除空格、括号、连字符
    normalized = re.sub(r'[\s\(\)\-]', '', phone.strip())

    # 已经是 E.164 格式
    if normalized.startswith('+'):
        return normalized

    # 带国家码但无 +（如 8613800138000）
    if normalized.startswith('86') and len(normalized) == 13:
        return '+' + normalized

    # 中国手机号（11位，1开头）
    if re.match(r'^1[3-9]\d{9}$', normalized):
        return '+86' + normalized

    # 其他情况，尝试添加 +
    if not normalized.startswith('+'):
        return '+' + normalized

    return normalized


def fetch_all_kratos_identities(kratos_admin_url: str) -> List[Dict]:
    """从 Kratos 获取所有 Identities（使用 page_token 分页）"""
    all_identities = []
    page_token = None
    page_size = 250

    print('📥 正在从 Kratos 获取所有用户...')

    while True:
        try:
            url = f'{kratos_admin_url}/admin/identities'
            params = {'page_size': page_size}
            if page_token:
                params['page_token'] = page_token

            response = requests.get(url, params=params, timeout=30)
            response.raise_for_status()

            identities = response.json()

            if not identities:
                break

            all_identities.extend(identities)
            print(f'   已获取 {len(all_identities)} 个 Identity...')

            # 从 Link header 获取下一页 token
            # 格式: <url?page_token=xxx>; rel="next", <url?page_token=yyy>; rel="first"
            link_header = response.headers.get('Link', '')
            next_token = None

            if link_header:
                for part in link_header.split(','):
                    if 'rel="next"' in part:
                        # 提取 page_token 参数
                        import urllib.parse
                        url_part = part.split(';')[0].strip(' <>')
                        parsed = urllib.parse.urlparse(url_part)
                        query_params = urllib.parse.parse_qs(parsed.query)
                        if 'page_token' in query_params:
                            next_token = query_params['page_token'][0]
                        break

            if not next_token:
                # 没有下一页
                break

            page_token = next_token

        except Exception as e:
            print(f'❌ 获取 Kratos Identities 失败 (page {page}): {e}')
            raise

    print(f'✅ 共获取 {len(all_identities)} 个 Kratos Identity\n')
    return all_identities


def build_phone_index(identities: List[Dict]) -> Tuple[Dict[str, str], int]:
    """建立手机号到 Kratos Identity ID 的映射"""
    phone_index = {}
    duplicates = set()

    print('🔨 建立手机号索引...')

    for identity in identities:
        traits = identity.get('traits', {})
        phone = traits.get('phone')

        if not phone:
            continue

        normalized_phone = normalize_phone(phone)
        if not normalized_phone:
            continue

        # 检测重复
        if normalized_phone in phone_index:
            duplicates.add(normalized_phone)
            print(f'   ⚠️  重复手机号: {normalized_phone}')
            continue

        phone_index[normalized_phone] = identity['id']

    print(f'✅ 索引建立完成: {len(phone_index)} 个唯一手机号')
    if duplicates:
        print(f'⚠️  发现 {len(duplicates)} 个重复手机号（已跳过）\n')
    else:
        print('')

    return phone_index, len(duplicates)


def fetch_backend_users(db_conn) -> List[Dict]:
    """从 Backend 数据库获取所有用户"""
    print('📊 从 Backend 数据库获取用户...')

    query = """
        SELECT
            id,
            username,
            phone,
            external_ids
        FROM users
        WHERE phone IS NOT NULL
        ORDER BY inserted_at ASC
    """

    with db_conn.cursor(cursor_factory=RealDictCursor) as cursor:
        cursor.execute(query)
        users = cursor.fetchall()

    print(f'✅ 共获取 {len(users)} 个有手机号的 Backend 用户\n')
    return users


def batch_update_backend_users(
    db_conn,
    updates: List[Tuple[str, str]],
    dry_run: bool
) -> int:
    """批量更新 Backend 用户的 external_ids.kratos"""
    if not updates:
        return 0

    print(f'   💾 批量更新 {len(updates)} 个用户...')

    if dry_run:
        print(f'   [DRY RUN] 跳过实际更新')
        return len(updates)

    try:
        with db_conn.cursor() as cursor:
            for kratos_id, user_id in updates:
                query = """
                    UPDATE users
                    SET
                        external_ids = jsonb_set(
                            COALESCE(external_ids, '{}'::jsonb),
                            '{kratos}',
                            to_jsonb(%s::text)
                        ),
                        updated_at = NOW()
                    WHERE id = %s
                """
                cursor.execute(query, (kratos_id, user_id))

        db_conn.commit()
        print(f'   ✅ 批量更新成功')
        return len(updates)

    except Exception as e:
        db_conn.rollback()
        print(f'   ❌ 批量更新失败: {e}')
        raise


def link_users(
    db_conn,
    backend_users: List[Dict],
    phone_index: Dict[str, str],
    stats: LinkStats,
    batch_size: int,
    dry_run: bool
) -> None:
    """匹配并关联用户"""
    print('🔗 开始匹配和关联用户...\n')

    updates = []
    processed = 0

    for user in backend_users:
        processed += 1

        # 检查是否已经关联
        external_ids = user.get('external_ids') or {}
        if external_ids.get('kratos'):
            stats.already_linked += 1
            if processed % 100 == 0:
                print(f'   [{processed}/{len(backend_users)}] 已处理...')
            continue

        # 规范化手机号
        normalized_phone = normalize_phone(user['phone'])
        if not normalized_phone:
            stats.not_matched += 1
            print(f'   ⚠️  用户 {user["username"]} 手机号无效: {user["phone"]}')
            continue

        # 在索引中查找
        kratos_id = phone_index.get(normalized_phone)
        if not kratos_id:
            stats.not_matched += 1
            print(f'   ⚠️  用户 {user["username"]} ({normalized_phone}) 在 Kratos 中未找到')
            continue

        # 添加到批量更新队列
        updates.append((kratos_id, user['id']))
        stats.matched += 1

        # 每 batch_size 个更新一次
        if len(updates) >= batch_size:
            batch_update_backend_users(db_conn, updates, dry_run)
            updates.clear()

        # 进度显示
        if processed % 100 == 0:
            print(f'   [{processed}/{len(backend_users)}] 已处理, 已匹配: {stats.matched}')

    # 处理剩余的更新
    if updates:
        batch_update_backend_users(db_conn, updates, dry_run)

    print(f'\n✅ 匹配完成')


def main():
    parser = argparse.ArgumentParser(
        description='通过手机号关联 Backend 用户与 OneAuth (Kratos)',
        formatter_class=argparse.RawDescriptionHelpFormatter
    )
    parser.add_argument(
        '--backend-db',
        default=os.getenv('BACKEND_DATABASE_URL',
                         'postgresql://postgres:postgres@localhost:5432/synnovator_dev'),
        help='Backend PostgreSQL 连接字符串'
    )
    parser.add_argument(
        '--kratos-url',
        default=os.getenv('KRATOS_ADMIN_URL', 'http://localhost:4434'),
        help='Kratos Admin API URL'
    )
    parser.add_argument(
        '--batch-size',
        type=int,
        default=int(os.getenv('BATCH_SIZE', '100')),
        help='批量更新大小'
    )
    parser.add_argument(
        '--dry-run',
        action='store_true',
        default=os.getenv('DRY_RUN', '').lower() in ('true', '1', 'yes'),
        help='模拟运行，不实际修改数据'
    )

    args = parser.parse_args()

    # 打印配置
    print('=' * 70)
    print('通过手机号关联 Backend 用户与 OneAuth (Kratos)')
    print('策略: OneAuth → Backend (高性能)')
    print('=' * 70)
    print(f'Backend 数据库: {args.backend_db}')
    print(f'Kratos Admin API: {args.kratos_url}')
    print(f'模拟运行: {"是" if args.dry_run else "否"}')
    print(f'批量大小: {args.batch_size}')
    if ENV_FILE_LOADED:
        print(f'环境配置: {ENV_FILE_LOADED}')
    print('=' * 70)

    if args.dry_run:
        print('\n⚠️  模拟运行模式，不会实际修改数据\n')

    stats = LinkStats()
    start_time = time.time()

    try:
        # 步骤 1: 获取所有 Kratos Identities
        kratos_identities = fetch_all_kratos_identities(args.kratos_url)
        stats.total_kratos_identities = len(kratos_identities)

        # 步骤 2: 建立手机号索引
        phone_index, duplicate_count = build_phone_index(kratos_identities)
        stats.duplicate_phones = duplicate_count

        # 步骤 3: 连接 Backend 数据库
        print('📡 连接 Backend 数据库...')
        db_conn = psycopg2.connect(args.backend_db)
        print('✅ 连接成功\n')

        # 步骤 4: 获取 Backend 用户
        backend_users = fetch_backend_users(db_conn)
        stats.total_backend_users = len(backend_users)

        # 步骤 5: 匹配并关联
        link_users(db_conn, backend_users, phone_index, stats, args.batch_size, args.dry_run)

        # 关闭数据库连接
        db_conn.close()

        # 打印统计信息
        duration = time.time() - start_time

        print('\n' + '=' * 70)
        print('关联完成！统计信息：')
        print('=' * 70)
        print(f'Kratos Identities:    {stats.total_kratos_identities}')
        print(f'Backend 用户:         {stats.total_backend_users} (有手机号)')
        print(f'已关联:               {stats.already_linked} (之前已关联)')
        print(f'本次匹配成功:         {stats.matched}')
        print(f'未匹配:               {stats.not_matched}')
        print(f'重复手机号(跳过):     {stats.duplicate_phones}')
        print(f'失败:                 {stats.errors}')
        print('=' * 70)
        print(f'执行时间: {duration:.2f} 秒')
        if duration > 0:
            print(f'平均速度: {stats.total_backend_users / duration:.0f} 用户/秒')
        print('=' * 70)

        # 提示
        if stats.not_matched > 0:
            print(f'\n⚠️  有 {stats.not_matched} 个用户未匹配到 Kratos Identity')
            print('   可能原因:')
            print('   1. 手机号在 Kratos 中不存在')
            print('   2. 手机号格式不一致')
            print('   3. 该用户未从 Keycloak 迁移到 Kratos')

        if args.dry_run:
            print('\n💡 这是模拟运行。要实际执行，请移除 --dry-run 参数\n')
        else:
            print('\n✅ 关联已完成！请验证结果。\n')

        return 0

    except Exception as e:
        print(f'\n❌ 脚本执行失败: {e}')
        import traceback
        traceback.print_exc()
        return 1


if __name__ == '__main__':
    sys.exit(main())
