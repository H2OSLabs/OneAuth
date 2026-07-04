#!/usr/bin/env python3
"""
Keycloak to Kratos User Migration Script

Usage:
    python migrate-keycloak-users.py --keycloak-export users.json --kratos-dsn "postgres://kratos:secret@localhost:5432/kratos"
"""

import json
import sys
import argparse
import psycopg2
import psycopg2.extras
from datetime import datetime
import uuid
import logging

logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(levelname)s - %(message)s')
logger = logging.getLogger(__name__)


class KeycloakToKratosMigrator:
    def __init__(self, kratos_dsn):
        self.conn = psycopg2.connect(kratos_dsn)
        self.cursor = self.conn.cursor()
        self.migrated_count = 0
        self.failed_count = 0
        self.failed_users = []

    def load_keycloak_users(self, json_file):
        """从 Keycloak 导出的 JSON 文件加载用户"""
        with open(json_file, 'r', encoding='utf-8') as f:
            content = f.read()

        # Remove BOM if present
        content = content.lstrip("\ufeff")

        try:
            data = json.loads(content)
        except json.JSONDecodeError as exc:
            logger.error("Failed to parse JSON export: %s", exc)

            # Fallback 1: JSON Lines (one user per line)
            users = []
            for line_no, line in enumerate(content.splitlines(), 1):
                line = line.strip()
                if not line:
                    continue
                try:
                    users.append(json.loads(line))
                except json.JSONDecodeError:
                    continue
            if users:
                logger.warning("Detected JSON Lines export; loaded %d users", len(users))
                return users

            # Fallback 2: parse first JSON object and ignore trailing content
            decoder = json.JSONDecoder()
            try:
                data, idx = decoder.raw_decode(content)
                trailing = content[idx:].strip()
                if trailing:
                    logger.warning("Trailing non-JSON content detected after byte %d; ignoring", idx)
            except json.JSONDecodeError as exc2:
                raise ValueError("Invalid Keycloak export format: not valid JSON or JSON Lines") from exc2

        # 支持不同的导出格式
        if isinstance(data, list):
            return data
        elif isinstance(data, dict) and 'users' in data:
            return data['users']
        else:
            raise ValueError("Invalid Keycloak export format")

    def map_keycloak_to_kratos_traits(self, keycloak_user):
        """将 Keycloak 用户字段映射到 Kratos traits"""
        traits = {}
        
        # 基本字段
        if keycloak_user.get('email'):
            traits['email'] = keycloak_user['email']
        
        if keycloak_user.get('username'):
            traits['username'] = keycloak_user['username']
        
        # 姓名
        if keycloak_user.get('firstName') or keycloak_user.get('lastName'):
            traits['name'] = {
                'first': keycloak_user.get('firstName', ''),
                'last': keycloak_user.get('lastName', '')
            }
        
        # 自定义属性
        attributes = keycloak_user.get('attributes', {})
        
        # 手机号
        if 'phone' in attributes:
            phone = attributes['phone']
            if isinstance(phone, list):
                phone = phone[0] if phone else None
            if phone:
                traits['phone'] = phone
        
        # 其他自定义字段可以存储到 metadata
        custom_attrs = {}
        for key, value in attributes.items():
            if key not in ['phone']:
                if isinstance(value, list):
                    custom_attrs[key] = value[0] if value else None
                else:
                    custom_attrs[key] = value
        
        return traits, custom_attrs

    def identity_exists(self, email=None, username=None):
        """检查用户是否已存在"""
        if email:
            self.cursor.execute(
                "SELECT id FROM identities WHERE traits->>'email' = %s",
                (email,)
            )
            if self.cursor.fetchone():
                return True
        
        if username:
            self.cursor.execute(
                "SELECT id FROM identities WHERE traits->>'username' = %s",
                (username,)
            )
            if self.cursor.fetchone():
                return True
        
        return False

    def migrate_user(self, keycloak_user, dry_run=False):
        """迁移单个用户"""
        try:
            username = keycloak_user.get('username')
            email = keycloak_user.get('email')
            
            # 检查必填字段
            if not email and not username:
                logger.warning(f"Skipping user without email or username: {keycloak_user.get('id')}")
                return False
            
            # 检查是否已存在
            if self.identity_exists(email, username):
                logger.info(f"User already exists: {email or username}")
                return True
            
            # 映射字段
            traits, custom_attrs = self.map_keycloak_to_kratos_traits(keycloak_user)
            
            identity_id = str(uuid.uuid4())
            now = datetime.utcnow()
            
            # 确定用户状态
            state = 'active'
            if not keycloak_user.get('enabled', True):
                state = 'inactive'
            if not keycloak_user.get('emailVerified', False):
                # 可以设置为需要验证邮箱
                pass
            
            # 准备 metadata
            metadata_public = {
                'migrated_from_keycloak': True,
                'migration_date': now.isoformat(),
                'keycloak_id': keycloak_user.get('id'),
                'custom_attributes': custom_attrs
            }
            
            if dry_run:
                logger.info(f"[DRY RUN] Would migrate user: {email or username}")
                logger.debug(f"  Traits: {json.dumps(traits, indent=2)}")
                return True
            
            # 插入到 identities 表
            self.cursor.execute("""
                INSERT INTO identities (
                    id,
                    nid,
                    schema_id,
                    traits,
                    state,
                    state_changed_at,
                    created_at,
                    updated_at,
                    metadata_public
                ) VALUES (
                    %s,
                    (SELECT id FROM networks LIMIT 1),
                    'default',
                    %s,
                    %s,
                    %s,
                    %s,
                    %s,
                    %s
                )
            """, (
                identity_id,
                json.dumps(traits),
                state,
                now,
                now,
                now,
                json.dumps(metadata_public)
            ))
            
            logger.info(f"✅ Migrated user: {email or username} (ID: {identity_id})")
            self.migrated_count += 1
            return True
            
        except Exception as e:
            logger.error(f"❌ Failed to migrate user {keycloak_user.get('username')}: {str(e)}")
            self.failed_count += 1
            self.failed_users.append({
                'username': keycloak_user.get('username'),
                'email': keycloak_user.get('email'),
                'error': str(e)
            })
            return False

    def migrate_all_users(self, users, dry_run=False):
        """迁移所有用户"""
        total = len(users)
        logger.info(f"Starting migration of {total} users...")
        
        for i, user in enumerate(users, 1):
            logger.info(f"Processing user {i}/{total}...")
            self.migrate_user(user, dry_run)
        
        if not dry_run:
            self.conn.commit()
            logger.info(f"✅ Migration completed!")
        else:
            logger.info(f"[DRY RUN] Migration simulation completed")
        
        logger.info(f"Summary: {self.migrated_count} migrated, {self.failed_count} failed")
        
        if self.failed_users:
            logger.warning(f"Failed users: {json.dumps(self.failed_users, indent=2)}")

    def close(self):
        """关闭数据库连接"""
        self.cursor.close()
        self.conn.close()


def main():
    parser = argparse.ArgumentParser(description='Migrate users from Keycloak to Kratos')
    parser.add_argument('--keycloak-export', required=True, help='Path to Keycloak users export JSON file')
    parser.add_argument('--kratos-dsn', required=True, help='Kratos PostgreSQL DSN')
    parser.add_argument('--dry-run', action='store_true', help='Simulate migration without writing to database')
    parser.add_argument('--verbose', action='store_true', help='Enable verbose logging')
    
    args = parser.parse_args()
    
    if args.verbose:
        logger.setLevel(logging.DEBUG)
    
    try:
        migrator = KeycloakToKratosMigrator(args.kratos_dsn)
        users = migrator.load_keycloak_users(args.keycloak_export)
        
        logger.info(f"Loaded {len(users)} users from Keycloak export")
        
        if args.dry_run:
            logger.info("Running in DRY RUN mode - no changes will be made")
        
        migrator.migrate_all_users(users, dry_run=args.dry_run)
        migrator.close()
        
        return 0
        
    except Exception as e:
        logger.error(f"Migration failed: {str(e)}")
        import traceback
        traceback.print_exc()
        return 1


if __name__ == '__main__':
    sys.exit(main())
