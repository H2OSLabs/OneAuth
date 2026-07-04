-- 诊断特定用户的 credentials 状态
-- 使用方法：psql -d oneauth_kratos -f diagnose-identity.sql

-- 1. 查看用户基本信息
SELECT '=== 用户基本信息 ===' as section;
SELECT id, state, schema_id, traits, created_at
FROM identities
WHERE traits::text LIKE '%13814953179%';

-- 2. 查看 credential types
SELECT '=== Credential Types ===' as section;
SELECT * FROM identity_credential_types;

-- 3. 查看该用户的所有 credentials
SELECT '=== 用户的 Credentials ===' as section;
SELECT
    ic.id as credential_id,
    ict.name as credential_type,
    ic.config,
    ic.created_at
FROM identity_credentials ic
JOIN identity_credential_types ict ON ic.identity_credential_type_id = ict.id
WHERE ic.identity_id = (
    SELECT id FROM identities WHERE traits::text LIKE '%13814953179%' LIMIT 1
);

-- 4. 查看该用户的 credential identifiers
SELECT '=== 用户的 Credential Identifiers ===' as section;
SELECT
    ici.id,
    ici.identifier,
    ict.name as credential_type,
    ici.created_at
FROM identity_credential_identifiers ici
JOIN identity_credentials ic ON ici.identity_credential_id = ic.id
JOIN identity_credential_types ict ON ici.identity_credential_type_id = ict.id
WHERE ic.identity_id = (
    SELECT id FROM identities WHERE traits::text LIKE '%13814953179%' LIMIT 1
);

-- 5. 查看该用户的 verifiable addresses
SELECT '=== 用户的 Verifiable Addresses ===' as section;
SELECT id, value, via, status, verified, verified_at
FROM identity_verifiable_addresses
WHERE identity_id = (
    SELECT id FROM identities WHERE traits::text LIKE '%13814953179%' LIMIT 1
);

-- 6. 查看该用户的 recovery addresses
SELECT '=== 用户的 Recovery Addresses ===' as section;
SELECT id, value, via
FROM identity_recovery_addresses
WHERE identity_id = (
    SELECT id FROM identities WHERE traits::text LIKE '%13814953179%' LIMIT 1
);

-- 7. 检查是否有任何有 phone 但没有 code credential 的用户
SELECT '=== 有 phone 但没有 code credential 的用户 ===' as section;
SELECT i.id, i.traits->>'phone' as phone, i.traits->>'email' as email
FROM identities i
WHERE i.traits->>'phone' IS NOT NULL
  AND i.traits->>'phone' != ''
  AND NOT EXISTS (
      SELECT 1 FROM identity_credentials ic
      WHERE ic.identity_id = i.id
        AND ic.identity_credential_type_id = (
            SELECT id FROM identity_credential_types WHERE name = 'code'
        )
  )
LIMIT 20;
