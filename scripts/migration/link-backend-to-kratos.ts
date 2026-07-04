#!/usr/bin/env tsx
/**
 * Backend 用户与 OneAuth (Kratos) 关联脚本
 *
 * 功能：
 * 1. 从 Backend PostgreSQL 数据库读取所有用户（有 keycloak ID）
 * 2. 在 Kratos 中查找对应的身份（通过 metadata.keycloak_id 或 email/phone）
 * 3. 将 Kratos identity ID 写回 Backend 数据库的 external_ids.kratos 字段
 *
 * 使用场景：
 * - 用户数据已从 Keycloak 迁移到 Kratos
 * - Backend 数据库中只有 keycloak ID
 * - 需要建立 Backend 与 Kratos 的关联
 *
 * 使用方法：
 *   npm install tsx pg @ory/kratos-client dotenv
 *   tsx scripts/migration/link-backend-to-kratos.ts
 *
 * 环境变量：
 *   BACKEND_DATABASE_URL - Backend PostgreSQL 连接字符串
 *   KRATOS_ADMIN_URL - Kratos Admin API URL (默认: http://localhost:4434)
 *   DRY_RUN - 设置为 true 时只模拟执行，不实际修改数据
 */

import { Client } from 'pg';
import { Configuration, V0alpha2Api } from '@ory/kratos-client';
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
}

// 统计信息
interface LinkStats {
  total: number;
  alreadyLinked: number;
  linkedByKeycloakId: number;
  linkedByEmail: number;
  linkedByPhone: number;
  notFound: number;
  errors: number;
}

const stats: LinkStats = {
  total: 0,
  alreadyLinked: 0,
  linkedByKeycloakId: 0,
  linkedByEmail: 0,
  linkedByPhone: 0,
  notFound: 0,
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

  // 如果以 86 开头（13 位数字），添加 +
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
      role
    FROM users
    ORDER BY inserted_at ASC
  `;

  const result = await client.query(query);
  return result.rows;
}

/**
 * 在 Kratos 中查找身份（通过 Keycloak ID）
 */
async function findKratosIdentityByKeycloakId(
  keycloakId: string
): Promise<string | null> {
  try {
    console.log(`  🔍 通过 Keycloak ID 查找: ${keycloakId}`);

    // 列出所有身份并过滤
    const response = await identityApi.adminListIdentities({
      perPage: 1000, // 如果用户很多，需要分页处理
    });

    const identity = response.data.find(
      (id: any) => id.metadata_public?.keycloak_id === keycloakId
    );

    if (identity) {
      console.log(`  ✅ 找到: Kratos ID = ${identity.id}`);
      return identity.id;
    }

    console.log(`  ⚠️  未找到匹配的 Kratos Identity`);
    return null;

  } catch (error: any) {
    console.error(`  ❌ 查找失败:`, error.response?.data || error.message);
    return null;
  }
}

/**
 * 在 Kratos 中查找身份（通过 Email）
 */
async function findKratosIdentityByEmail(
  email: string
): Promise<string | null> {
  try {
    console.log(`  🔍 通过 Email 查找: ${email}`);

    const response = await identityApi.adminListIdentities({
      credentialsIdentifier: email,
    });

    if (response.data && response.data.length > 0) {
      const identity = response.data[0];
      console.log(`  ✅ 找到: Kratos ID = ${identity.id}`);
      return identity.id;
    }

    console.log(`  ⚠️  未找到匹配的 Kratos Identity`);
    return null;

  } catch (error: any) {
    console.error(`  ❌ 查找失败:`, error.response?.data || error.message);
    return null;
  }
}

/**
 * 在 Kratos 中查找身份（通过 Phone）
 */
async function findKratosIdentityByPhone(
  phone: string
): Promise<string | null> {
  try {
    const normalizedPhone = normalizePhone(phone);
    if (!normalizedPhone) return null;

    console.log(`  🔍 通过 Phone 查找: ${normalizedPhone}`);

    const response = await identityApi.adminListIdentities({
      credentialsIdentifier: normalizedPhone,
    });

    if (response.data && response.data.length > 0) {
      const identity = response.data[0];
      console.log(`  ✅ 找到: Kratos ID = ${identity.id}`);
      return identity.id;
    }

    console.log(`  ⚠️  未找到匹配的 Kratos Identity`);
    return null;

  } catch (error: any) {
    console.error(`  ❌ 查找失败:`, error.response?.data || error.message);
    return null;
  }
}

/**
 * 查找 Kratos Identity（多种方式）
 */
async function findKratosIdentity(user: BackendUser): Promise<{
  kratosId: string | null;
  method: 'keycloak' | 'email' | 'phone' | null;
}> {
  // 方法 1: 通过 Keycloak ID 查找（最准确）
  if (user.external_ids?.keycloak) {
    const kratosId = await findKratosIdentityByKeycloakId(user.external_ids.keycloak);
    if (kratosId) {
      return { kratosId, method: 'keycloak' };
    }
  }

  // 方法 2: 通过 Email 查找
  if (user.email) {
    const kratosId = await findKratosIdentityByEmail(user.email);
    if (kratosId) {
      return { kratosId, method: 'email' };
    }
  }

  // 方法 3: 通过 Phone 查找
  if (user.phone) {
    const kratosId = await findKratosIdentityByPhone(user.phone);
    if (kratosId) {
      return { kratosId, method: 'phone' };
    }
  }

  return { kratosId: null, method: null };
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
    console.log(`  💾 更新 Backend 用户 external_ids.kratos: ${kratosId}`);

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
 * 关联单个用户
 */
async function linkUser(client: Client, user: BackendUser): Promise<void> {
  console.log(`\n[${ stats.total + 1}] 处理用户: ${user.username} (${user.id})`);
  console.log(`  Keycloak ID: ${user.external_ids?.keycloak || '无'}`);
  console.log(`  Email: ${user.email || '无'}`);
  console.log(`  Phone: ${user.phone || '无'}`);

  stats.total++;

  // 检查是否已经关联过
  if (user.external_ids?.kratos) {
    console.log(`  ✓ 已关联: Kratos ID = ${user.external_ids.kratos}`);
    stats.alreadyLinked++;
    return;
  }

  // 查找 Kratos Identity
  const { kratosId, method } = await findKratosIdentity(user);

  if (!kratosId) {
    console.log(`  ❌ 失败: 无法在 Kratos 中找到对应的身份`);
    stats.notFound++;
    return;
  }

  // 更新 Backend 数据库
  const updated = await updateBackendUserKratosId(client, user.id, kratosId);

  if (updated) {
    if (method === 'keycloak') {
      stats.linkedByKeycloakId++;
    } else if (method === 'email') {
      stats.linkedByEmail++;
    } else if (method === 'phone') {
      stats.linkedByPhone++;
    }
  } else {
    stats.errors++;
  }
}

/**
 * 主函数
 */
async function main() {
  console.log('='.repeat(60));
  console.log('Backend 用户与 OneAuth (Kratos) 关联脚本');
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
      console.log('⚠️  没有用户需要关联');
      return;
    }

    // 逐个关联用户
    for (const user of users) {
      await linkUser(client, user);
    }

    // 打印统计信息
    console.log('\n' + '='.repeat(60));
    console.log('关联完成！统计信息：');
    console.log('='.repeat(60));
    console.log(`总用户数:           ${stats.total}`);
    console.log(`已关联:             ${stats.alreadyLinked} (之前已关联过)`);
    console.log(`通过 Keycloak ID:   ${stats.linkedByKeycloakId}`);
    console.log(`通过 Email:         ${stats.linkedByEmail}`);
    console.log(`通过 Phone:         ${stats.linkedByPhone}`);
    console.log(`未找到:             ${stats.notFound}`);
    console.log(`失败:               ${stats.errors}`);
    console.log('='.repeat(60));

    const totalLinked = stats.linkedByKeycloakId + stats.linkedByEmail + stats.linkedByPhone;
    console.log(`\n✅ 本次成功关联: ${totalLinked} 个用户`);

    if (stats.notFound > 0) {
      console.log(`\n⚠️  警告: ${stats.notFound} 个用户在 Kratos 中未找到对应身份`);
      console.log(`   请检查这些用户是否已从 Keycloak 迁移到 Kratos`);
    }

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
