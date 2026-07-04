#!/usr/bin/env tsx
/**
 * Backend 用户与 OneAuth (Kratos) 同步脚本
 *
 * 功能：
 * 1. 从 Backend PostgreSQL 数据库读取所有用户
 * 2. 为每个用户在 Kratos 中创建对应的身份
 * 3. 将 Kratos identity ID 写回 Backend 数据库的 external_ids.kratos 字段
 *
 * 使用方法：
 *   npm install tsx pg @ory/kratos-client dotenv
 *   tsx scripts/migration/sync-backend-users-to-kratos.ts
 *
 * 环境变量：
 *   BACKEND_DATABASE_URL - Backend PostgreSQL 连接字符串
 *   KRATOS_ADMIN_URL - Kratos Admin API URL (默认: http://localhost:4434)
 *   DRY_RUN - 设置为 true 时只模拟执行，不实际修改数据
 */

import { Client } from 'pg';
import { Configuration, IdentityApi, V0alpha2Api } from '@ory/kratos-client';
import * as dotenv from 'dotenv';

// 加载环境变量
dotenv.config();

// 配置
const BACKEND_DATABASE_URL = process.env.BACKEND_DATABASE_URL ||
  'postgresql://postgres:postgres@localhost:5432/synnovator_dev';
const KRATOS_ADMIN_URL = process.env.KRATOS_ADMIN_URL || 'http://localhost:4434';
const DRY_RUN = process.env.DRY_RUN === 'true';

// Kratos API 客户端
const kratosConfig = new Configuration({
  basePath: KRATOS_ADMIN_URL,
});
const identityApi = new V0alpha2Api(kratosConfig);

// Backend 用户类型
interface BackendUser {
  id: string;
  username: string;
  email: string | null;
  phone: string | null;
  external_ids: {
    keycloak?: string;
    wechat_unionid?: string;
    wechat_openid?: string;
    kratos?: string;
  };
  role: string;
  inserted_at: Date;
  updated_at: Date;
}

// 统计信息
interface SyncStats {
  total: number;
  alreadySynced: number;
  created: number;
  updated: number;
  skipped: number;
  errors: number;
}

const stats: SyncStats = {
  total: 0,
  alreadySynced: 0,
  created: 0,
  updated: 0,
  skipped: 0,
  errors: 0,
};

/**
 * 规范化手机号为 E.164 格式
 */
function normalizePhone(phone: string | null): string | null {
  if (!phone) return null;

  // 移除所有空格、括号、连字符
  let normalized = phone.replace(/[\s\(\)\-]/g, '');

  // 如果以 +86 开头，直接返回
  if (normalized.startsWith('+86')) {
    return normalized;
  }

  // 如果以 86 开头（11 位数字），添加 +
  if (normalized.startsWith('86') && normalized.length === 13) {
    return '+' + normalized;
  }

  // 中国手机号（11 位），添加 +86
  if (/^1[3-9]\d{9}$/.test(normalized)) {
    return '+86' + normalized;
  }

  // 其他情况，原样返回
  return phone;
}

/**
 * 从 Backend 数据库获取所有用户
 */
async function fetchBackendUsers(client: Client): Promise<BackendUser[]> {
  const query = `
    SELECT
      id,
      username,
      email,
      phone,
      external_ids,
      role,
      inserted_at,
      updated_at
    FROM users
    ORDER BY inserted_at ASC
  `;

  const result = await client.query(query);
  return result.rows;
}

/**
 * 在 Kratos 中创建身份
 */
async function createKratosIdentity(user: BackendUser): Promise<string | null> {
  try {
    // 准备 traits
    const traits: any = {
      username: user.username,
    };

    if (user.email) {
      traits.email = user.email;
    }

    if (user.phone) {
      traits.phone = normalizePhone(user.phone);
    }

    // 准备 metadata
    const metadata = {
      backend_user_id: user.id,
      backend_role: user.role,
      migrated_at: new Date().toISOString(),
      migration_source: 'backend_sync_script',
    };

    // 如果有 Keycloak ID，也添加到 metadata
    if (user.external_ids?.keycloak) {
      (metadata as any).keycloak_id = user.external_ids.keycloak;
    }

    // 如果有微信 unionid，也添加到 metadata
    if (user.external_ids?.wechat_unionid) {
      (metadata as any).wechat_unionid = user.external_ids.wechat_unionid;
    }

    if (user.external_ids?.wechat_openid) {
      (metadata as any).wechat_openid = user.external_ids.wechat_openid;
    }

    console.log(`  创建 Kratos 身份: username=${user.username}, email=${user.email}, phone=${traits.phone}`);

    if (DRY_RUN) {
      console.log(`  [DRY RUN] 跳过实际创建`);
      return `dry-run-${user.id}`;
    }

    // 创建身份
    const response = await identityApi.adminCreateIdentity({
      createIdentityBody: {
        schema_id: 'default',
        traits,
        metadata_public: metadata,
        state: 'active',
      },
    });

    console.log(`  ✅ 创建成功: Kratos ID = ${response.data.id}`);
    return response.data.id;

  } catch (error: any) {
    if (error.response?.status === 409) {
      // 身份已存在（通过 email 或 phone 去重）
      console.log(`  ⚠️  Kratos 身份已存在（email/phone 冲突）`);

      // 尝试通过 traits.phone 或 traits.email 查找现有身份
      try {
        const searchQuery = user.phone
          ? `traits.phone:"${normalizePhone(user.phone)}"`
          : user.email
            ? `traits.email:"${user.email}"`
            : null;

        if (!searchQuery) {
          console.log(`  ❌ 无法查找现有身份（没有 phone 或 email）`);
          return null;
        }

        console.log(`  🔍 查找现有身份: ${searchQuery}`);
        const searchResult = await identityApi.adminListIdentities({
          credentialsIdentifier: user.phone || user.email || undefined,
        });

        if (searchResult.data && searchResult.data.length > 0) {
          const existingId = searchResult.data[0].id;
          console.log(`  ✅ 找到现有身份: ${existingId}`);
          return existingId;
        }
      } catch (searchError) {
        console.error(`  ❌ 查找现有身份失败:`, searchError);
      }

      return null;
    }

    console.error(`  ❌ 创建 Kratos 身份失败:`, error.response?.data || error.message);
    return null;
  }
}

/**
 * 更新 Backend 用户的 external_ids.kratos 字段
 */
async function updateBackendUserKratosId(
  client: Client,
  userId: string,
  kratosId: string
): Promise<boolean> {
  try {
    console.log(`  更新 Backend 用户 external_ids.kratos: ${kratosId}`);

    if (DRY_RUN) {
      console.log(`  [DRY RUN] 跳过实际更新`);
      return true;
    }

    const query = `
      UPDATE users
      SET
        external_ids = jsonb_set(
          COALESCE(external_ids, '{}'::jsonb),
          '{kratos}',
          to_jsonb($1::text)
        ),
        updated_at = NOW()
      WHERE id = $2
    `;

    await client.query(query, [kratosId, userId]);
    console.log(`  ✅ 更新成功`);
    return true;

  } catch (error: any) {
    console.error(`  ❌ 更新 Backend 数据库失败:`, error.message);
    return false;
  }
}

/**
 * 同步单个用户
 */
async function syncUser(client: Client, user: BackendUser): Promise<void> {
  console.log(`\n[${stats.total + 1}] 处理用户: ${user.username} (${user.id})`);

  stats.total++;

  // 检查是否已经同步过
  if (user.external_ids?.kratos) {
    console.log(`  ✓ 已同步: Kratos ID = ${user.external_ids.kratos}`);
    stats.alreadySynced++;
    return;
  }

  // 检查是否有 email 或 phone（至少需要一个）
  if (!user.email && !user.phone) {
    console.log(`  ⚠️  跳过: 用户没有 email 或 phone，无法在 Kratos 中创建身份`);
    stats.skipped++;
    return;
  }

  // 在 Kratos 中创建身份
  const kratosId = await createKratosIdentity(user);

  if (!kratosId) {
    console.log(`  ❌ 失败: 无法创建或找到 Kratos 身份`);
    stats.errors++;
    return;
  }

  // 更新 Backend 数据库
  const updated = await updateBackendUserKratosId(client, user.id, kratosId);

  if (updated) {
    stats.created++;
  } else {
    stats.errors++;
  }
}

/**
 * 主函数
 */
async function main() {
  console.log('='.repeat(60));
  console.log('Backend 用户与 OneAuth (Kratos) 同步脚本');
  console.log('='.repeat(60));
  console.log(`Backend 数据库: ${BACKEND_DATABASE_URL}`);
  console.log(`Kratos Admin API: ${KRATOS_ADMIN_URL}`);
  console.log(`模拟运行 (DRY_RUN): ${DRY_RUN ? '是' : '否'}`);
  console.log('='.repeat(60));

  if (DRY_RUN) {
    console.log('\n⚠️  注意: 当前为模拟运行模式，不会实际修改数据\n');
  }

  // 连接 Backend 数据库
  const client = new Client({
    connectionString: BACKEND_DATABASE_URL,
  });

  try {
    console.log('\n📡 连接 Backend 数据库...');
    await client.connect();
    console.log('✅ 连接成功\n');

    // 获取所有用户
    console.log('📊 获取 Backend 用户列表...');
    const users = await fetchBackendUsers(client);
    console.log(`✅ 找到 ${users.length} 个用户\n`);

    if (users.length === 0) {
      console.log('⚠️  没有用户需要同步');
      return;
    }

    // 逐个同步用户
    for (const user of users) {
      await syncUser(client, user);
    }

    // 打印统计信息
    console.log('\n' + '='.repeat(60));
    console.log('同步完成！统计信息：');
    console.log('='.repeat(60));
    console.log(`总用户数:       ${stats.total}`);
    console.log(`已同步:         ${stats.alreadySynced} (之前已同步过)`);
    console.log(`新创建:         ${stats.created} (本次新同步)`);
    console.log(`跳过:           ${stats.skipped} (无 email/phone)`);
    console.log(`失败:           ${stats.errors}`);
    console.log('='.repeat(60));

    if (DRY_RUN) {
      console.log('\n💡 提示: 这是模拟运行。要实际执行，请移除 DRY_RUN 环境变量\n');
    }

  } catch (error: any) {
    console.error('\n❌ 脚本执行失败:', error.message);
    console.error(error);
    process.exit(1);
  } finally {
    await client.end();
  }
}

// 运行脚本
main().catch((error) => {
  console.error('未捕获的错误:', error);
  process.exit(1);
});
