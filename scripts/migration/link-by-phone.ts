#!/usr/bin/env tsx
/**
 * 通过手机号关联 Backend 用户与 OneAuth (Kratos) 身份
 *
 * 策略: OneAuth → Backend（高性能）
 * 1. 一次性从 Kratos 获取所有 Identities
 * 2. 建立手机号索引（HashMap）
 * 3. 遍历 Backend 用户，通过索引快速匹配
 * 4. 批量更新 Backend 数据库
 *
 * 适合场景:
 * - 用户数据已从 Keycloak 迁移到 Kratos
 * - Backend 和 Kratos 都有手机号数据
 * - 生产环境有大量用户（10000+）
 *
 * 使用方法:
 *   npm install tsx pg @ory/kratos-client dotenv
 *   tsx scripts/migration/link-by-phone.ts
 */

import { Client } from 'pg';
import { Configuration, V0alpha2Api, Identity } from '@ory/kratos-client';
import * as dotenv from 'dotenv';

// 加载环境变量
dotenv.config();

// 配置
const BACKEND_DATABASE_URL = process.env.BACKEND_DATABASE_URL ||
  'postgresql://postgres:postgres@localhost:5432/synnovator_dev';
const KRATOS_ADMIN_URL = process.env.KRATOS_ADMIN_URL || 'http://localhost:4434';
const DRY_RUN = process.env.DRY_RUN === 'true';
const BATCH_SIZE = parseInt(process.env.BATCH_SIZE || '100', 10); // 批量更新大小

// Kratos API 客户端
const kratosConfig = new Configuration({
  basePath: KRATOS_ADMIN_URL,
});
const identityApi = new V0alpha2Api(kratosConfig);

// Backend 用户类型
interface BackendUser {
  id: string;
  username: string;
  phone: string | null;
  external_ids: {
    kratos?: string;
  };
}

// 统计信息
interface LinkStats {
  totalBackendUsers: number;
  totalKratosIdentities: number;
  alreadyLinked: number;
  matched: number;
  notMatched: number;
  duplicatePhones: number;
  errors: number;
}

const stats: LinkStats = {
  totalBackendUsers: 0,
  totalKratosIdentities: 0,
  alreadyLinked: 0,
  matched: 0,
  notMatched: 0,
  duplicatePhones: 0,
  errors: 0,
};

/**
 * 规范化手机号为统一格式
 *
 * 支持多种输入格式:
 * - 13800138000 (中国11位)
 * - 8613800138000 (带国家码)
 * - +8613800138000 (E.164)
 * - +1234567890 (其他国家)
 */
function normalizePhone(phone: string | null | undefined): string | null {
  if (!phone) return null;

  // 移除所有空格、括号、连字符
  let normalized = phone.trim().replace(/[\s\(\)\-]/g, '');

  // 已经是 E.164 格式
  if (normalized.startsWith('+')) {
    return normalized;
  }

  // 带国家码但无 +（如 8613800138000）
  if (normalized.startsWith('86') && normalized.length === 13) {
    return '+' + normalized;
  }

  // 中国手机号（11位，1开头）
  if (/^1[3-9]\d{9}$/.test(normalized)) {
    return '+86' + normalized;
  }

  // 其他情况，尝试添加 +
  if (!normalized.startsWith('+')) {
    return '+' + normalized;
  }

  return normalized;
}

/**
 * 从 Kratos 获取所有 Identities（分页）
 */
async function fetchAllKratosIdentities(): Promise<Identity[]> {
  const allIdentities: Identity[] = [];
  let page = 0;
  const perPage = 250; // 每页250个

  console.log('📥 正在从 Kratos 获取所有用户...');

  while (true) {
    try {
      const response = await identityApi.adminListIdentities({
        page: page,
        perPage: perPage,
      });

      const identities = response.data;
      if (!identities || identities.length === 0) {
        break;
      }

      allIdentities.push(...identities);
      console.log(`   已获取 ${allIdentities.length} 个 Identity...`);

      // 如果返回的数量少于 perPage，说明已经到最后一页
      if (identities.length < perPage) {
        break;
      }

      page++;
    } catch (error: any) {
      console.error(`❌ 获取 Kratos Identities 失败 (page ${page}):`, error.message);
      throw error;
    }
  }

  console.log(`✅ 共获取 ${allIdentities.length} 个 Kratos Identity\n`);
  return allIdentities;
}

/**
 * 建立手机号到 Kratos Identity ID 的映射
 */
function buildPhoneIndex(identities: Identity[]): Map<string, string> {
  const phoneIndex = new Map<string, string>();
  const duplicates = new Set<string>();

  console.log('🔨 建立手机号索引...');

  for (const identity of identities) {
    const phone = identity.traits?.phone;
    if (!phone) continue;

    const normalizedPhone = normalizePhone(phone);
    if (!normalizedPhone) continue;

    // 检测重复
    if (phoneIndex.has(normalizedPhone)) {
      duplicates.add(normalizedPhone);
      console.warn(`   ⚠️  重复手机号: ${normalizedPhone}`);
      continue;
    }

    phoneIndex.set(normalizedPhone, identity.id);
  }

  console.log(`✅ 索引建立完成: ${phoneIndex.size} 个唯一手机号`);
  if (duplicates.size > 0) {
    console.warn(`⚠️  发现 ${duplicates.size} 个重复手机号（已跳过）\n`);
    stats.duplicatePhones = duplicates.size;
  } else {
    console.log('');
  }

  return phoneIndex;
}

/**
 * 从 Backend 数据库获取所有用户
 */
async function fetchBackendUsers(client: Client): Promise<BackendUser[]> {
  console.log('📊 从 Backend 数据库获取用户...');

  const query = `
    SELECT
      id,
      username,
      phone,
      external_ids
    FROM users
    WHERE phone IS NOT NULL
    ORDER BY inserted_at ASC
  `;

  const result = await client.query(query);
  console.log(`✅ 共获取 ${result.rows.length} 个有手机号的 Backend 用户\n`);

  return result.rows;
}

/**
 * 批量更新 Backend 用户的 external_ids.kratos
 */
async function batchUpdateBackendUsers(
  client: Client,
  updates: Array<{ userId: string; kratosId: string }>
): Promise<number> {
  if (updates.length === 0) return 0;

  console.log(`   💾 批量更新 ${updates.length} 个用户...`);

  if (DRY_RUN) {
    console.log(`   [DRY RUN] 跳过实际更新`);
    return updates.length;
  }

  try {
    // 使用事务批量更新
    await client.query('BEGIN');

    for (const { userId, kratosId } of updates) {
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
    }

    await client.query('COMMIT');
    console.log(`   ✅ 批量更新成功`);
    return updates.length;

  } catch (error: any) {
    await client.query('ROLLBACK');
    console.error(`   ❌ 批量更新失败:`, error.message);
    throw error;
  }
}

/**
 * 匹配并关联用户
 */
async function linkUsers(
  client: Client,
  backendUsers: BackendUser[],
  phoneIndex: Map<string, string>
): Promise<void> {
  console.log('🔗 开始匹配和关联用户...\n');

  const updates: Array<{ userId: string; kratosId: string }> = [];
  let processed = 0;

  for (const user of backendUsers) {
    processed++;

    // 检查是否已经关联
    if (user.external_ids?.kratos) {
      stats.alreadyLinked++;
      if (processed % 100 === 0) {
        console.log(`   [${processed}/${backendUsers.length}] 已处理...`);
      }
      continue;
    }

    // 规范化手机号
    const normalizedPhone = normalizePhone(user.phone);
    if (!normalizedPhone) {
      stats.notMatched++;
      console.warn(`   ⚠️  用户 ${user.username} 手机号无效: ${user.phone}`);
      continue;
    }

    // 在索引中查找
    const kratosId = phoneIndex.get(normalizedPhone);
    if (!kratosId) {
      stats.notMatched++;
      console.warn(`   ⚠️  用户 ${user.username} (${normalizedPhone}) 在 Kratos 中未找到`);
      continue;
    }

    // 添加到批量更新队列
    updates.push({ userId: user.id, kratosId });
    stats.matched++;

    // 每 BATCH_SIZE 个更新一次
    if (updates.length >= BATCH_SIZE) {
      await batchUpdateBackendUsers(client, updates);
      updates.length = 0; // 清空队列
    }

    // 进度显示
    if (processed % 100 === 0) {
      console.log(`   [${processed}/${backendUsers.length}] 已处理, 已匹配: ${stats.matched}`);
    }
  }

  // 处理剩余的更新
  if (updates.length > 0) {
    await batchUpdateBackendUsers(client, updates);
  }

  console.log(`\n✅ 匹配完成`);
}

/**
 * 主函数
 */
async function main() {
  console.log('='.repeat(70));
  console.log('通过手机号关联 Backend 用户与 OneAuth (Kratos)');
  console.log('策略: OneAuth → Backend (高性能)');
  console.log('='.repeat(70));
  console.log(`Backend 数据库: ${BACKEND_DATABASE_URL}`);
  console.log(`Kratos Admin API: ${KRATOS_ADMIN_URL}`);
  console.log(`模拟运行: ${DRY_RUN ? '是' : '否'}`);
  console.log(`批量大小: ${BATCH_SIZE}`);
  console.log('='.repeat(70));

  if (DRY_RUN) {
    console.log('\n⚠️  模拟运行模式，不会实际修改数据\n');
  }

  const startTime = Date.now();

  try {
    // 步骤 1: 获取所有 Kratos Identities
    const kratosIdentities = await fetchAllKratosIdentities();
    stats.totalKratosIdentities = kratosIdentities.length;

    // 步骤 2: 建立手机号索引
    const phoneIndex = buildPhoneIndex(kratosIdentities);

    // 步骤 3: 连接 Backend 数据库
    console.log('📡 连接 Backend 数据库...');
    const client = new Client({
      connectionString: BACKEND_DATABASE_URL,
    });
    await client.connect();
    console.log('✅ 连接成功\n');

    // 步骤 4: 获取 Backend 用户
    const backendUsers = await fetchBackendUsers(client);
    stats.totalBackendUsers = backendUsers.length;

    // 步骤 5: 匹配并关联
    await linkUsers(client, backendUsers, phoneIndex);

    // 关闭数据库连接
    await client.end();

    // 打印统计信息
    const duration = ((Date.now() - startTime) / 1000).toFixed(2);

    console.log('\n' + '='.repeat(70));
    console.log('关联完成！统计信息：');
    console.log('='.repeat(70));
    console.log(`Kratos Identities:    ${stats.totalKratosIdentities}`);
    console.log(`Backend 用户:         ${stats.totalBackendUsers} (有手机号)`);
    console.log(`已关联:               ${stats.alreadyLinked} (之前已关联)`);
    console.log(`本次匹配成功:         ${stats.matched}`);
    console.log(`未匹配:               ${stats.notMatched}`);
    console.log(`重复手机号(跳过):     ${stats.duplicatePhones}`);
    console.log(`失败:                 ${stats.errors}`);
    console.log('='.repeat(70));
    console.log(`执行时间: ${duration} 秒`);
    console.log(`平均速度: ${(stats.totalBackendUsers / parseFloat(duration)).toFixed(0)} 用户/秒`);
    console.log('='.repeat(70));

    // 提示
    if (stats.notMatched > 0) {
      console.log(`\n⚠️  有 ${stats.notMatched} 个用户未匹配到 Kratos Identity`);
      console.log('   可能原因:');
      console.log('   1. 手机号在 Kratos 中不存在');
      console.log('   2. 手机号格式不一致');
      console.log('   3. 该用户未从 Keycloak 迁移到 Kratos');
    }

    if (DRY_RUN) {
      console.log('\n💡 这是模拟运行。要实际执行，请移除 DRY_RUN 环境变量\n');
    } else {
      console.log('\n✅ 关联已完成！请验证结果。\n');
    }

  } catch (error: any) {
    console.error('\n❌ 脚本执行失败:', error.message);
    console.error(error);
    process.exit(1);
  }
}

// 运行脚本
main().catch((error) => {
  console.error('未捕获的错误:', error);
  process.exit(1);
});
