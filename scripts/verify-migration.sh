#!/bin/bash
# Verify Keycloak to Kratos Migration
# Usage: ./verify-migration.sh

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

KRATOS_DSN="${KRATOS_DSN:-postgres://kratos:secret@localhost:5432/kratos}"
KEYCLOAK_EXPORT="${KEYCLOAK_EXPORT:-users.json}"

echo "🔍 Keycloak to Kratos Migration Verification"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# 1. 检查用户数量
echo "1️⃣  Checking user counts..."

if [ -f "$KEYCLOAK_EXPORT" ]; then
    KEYCLOAK_COUNT=$(jq 'length' "$KEYCLOAK_EXPORT")
    echo -e "${BLUE}   Keycloak users:${NC} $KEYCLOAK_COUNT"
else
    echo -e "${YELLOW}   Warning: Keycloak export file not found${NC}"
    KEYCLOAK_COUNT=0
fi

KRATOS_COUNT=$(psql "$KRATOS_DSN" -t -c "SELECT COUNT(*) FROM identities;" | xargs)
echo -e "${BLUE}   Kratos identities:${NC} $KRATOS_COUNT"

if [ "$KEYCLOAK_COUNT" -eq "$KRATOS_COUNT" ]; then
    echo -e "${GREEN}   ✅ User counts match!${NC}"
else
    DIFF=$((KEYCLOAK_COUNT - KRATOS_COUNT))
    echo -e "${YELLOW}   ⚠️  Difference: $DIFF users${NC}"
fi

echo ""

# 2. 检查邮箱唯一性
echo "2️⃣  Checking email uniqueness..."

DUPLICATE_EMAILS=$(psql "$KRATOS_DSN" -t -c "
    SELECT COUNT(*) FROM (
        SELECT traits->>'email' as email, COUNT(*)
        FROM identities
        WHERE traits->>'email' IS NOT NULL
        GROUP BY traits->>'email'
        HAVING COUNT(*) > 1
    ) duplicates;" | xargs)

if [ "$DUPLICATE_EMAILS" -eq 0 ]; then
    echo -e "${GREEN}   ✅ No duplicate emails${NC}"
else
    echo -e "${RED}   ❌ Found $DUPLICATE_EMAILS duplicate emails${NC}"
    psql "$KRATOS_DSN" -c "
        SELECT traits->>'email' as email, COUNT(*)
        FROM identities
        WHERE traits->>'email' IS NOT NULL
        GROUP BY traits->>'email'
        HAVING COUNT(*) > 1;"
fi

echo ""

# 3. 检查用户名唯一性
echo "3️⃣  Checking username uniqueness..."

DUPLICATE_USERNAMES=$(psql "$KRATOS_DSN" -t -c "
    SELECT COUNT(*) FROM (
        SELECT traits->>'username' as username, COUNT(*)
        FROM identities
        WHERE traits->>'username' IS NOT NULL
        GROUP BY traits->>'username'
        HAVING COUNT(*) > 1
    ) duplicates;" | xargs)

if [ "$DUPLICATE_USERNAMES" -eq 0 ]; then
    echo -e "${GREEN}   ✅ No duplicate usernames${NC}"
else
    echo -e "${RED}   ❌ Found $DUPLICATE_USERNAMES duplicate usernames${NC}"
fi

echo ""

# 4. 检查必填字段
echo "4️⃣  Checking required fields..."

MISSING_EMAIL=$(psql "$KRATOS_DSN" -t -c "
    SELECT COUNT(*) FROM identities
    WHERE traits->>'email' IS NULL
    AND traits->>'username' IS NULL;" | xargs)

if [ "$MISSING_EMAIL" -eq 0 ]; then
    echo -e "${GREEN}   ✅ All users have email or username${NC}"
else
    echo -e "${YELLOW}   ⚠️  $MISSING_EMAIL users missing both email and username${NC}"
fi

echo ""

# 5. 检查迁移标记
echo "5️⃣  Checking migration markers..."

MIGRATED_USERS=$(psql "$KRATOS_DSN" -t -c "
    SELECT COUNT(*) FROM identities
    WHERE metadata_public @> '{\"migrated_from_keycloak\": true}';" | xargs)

echo -e "${BLUE}   Migrated users:${NC} $MIGRATED_USERS"

echo ""

# 6. 检查用户状态分布
echo "6️⃣  Checking user state distribution..."

psql "$KRATOS_DSN" -c "
    SELECT state, COUNT(*) as count
    FROM identities
    GROUP BY state
    ORDER BY count DESC;"

echo ""

# 7. 检查凭证
echo "7️⃣  Checking credentials..."

PASSWORD_COUNT=$(psql "$KRATOS_DSN" -t -c "
    SELECT COUNT(DISTINCT identity_id) FROM identity_credentials
    WHERE identity_credential_type_id = (
        SELECT id FROM identity_credential_types WHERE name = 'password'
    );" | xargs)

echo -e "${BLUE}   Users with password:${NC} $PASSWORD_COUNT"

CODE_COUNT=$(psql "$KRATOS_DSN" -t -c "
    SELECT COUNT(DISTINCT identity_id) FROM identity_credentials
    WHERE identity_credential_type_id = (
        SELECT id FROM identity_credential_types WHERE name = 'code'
    );" | xargs)

echo -e "${BLUE}   Users with code:${NC} $CODE_COUNT"

echo ""

# 8. 检查 Hydra 客户端
echo "8️⃣  Checking Hydra clients..."

HYDRA_ADMIN_URL="${HYDRA_ADMIN_URL:-http://localhost:4445}"
HYDRA_RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" "$HYDRA_ADMIN_URL/admin/clients")

if [ "$HYDRA_RESPONSE" = "200" ]; then
    HYDRA_CLIENT_COUNT=$(curl -s "$HYDRA_ADMIN_URL/admin/clients" | jq '. | length')
    echo -e "${GREEN}   ✅ Hydra is accessible${NC}"
    echo -e "${BLUE}   Total clients:${NC} $HYDRA_CLIENT_COUNT"
else
    echo -e "${YELLOW}   ⚠️  Cannot connect to Hydra Admin API${NC}"
fi

echo ""

# 总结
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📊 Verification Summary"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

ISSUES=0

if [ "$KEYCLOAK_COUNT" -ne "$KRATOS_COUNT" ] && [ "$KEYCLOAK_COUNT" -ne 0 ]; then
    ISSUES=$((ISSUES + 1))
    echo -e "${YELLOW}⚠️  User count mismatch${NC}"
fi

if [ "$DUPLICATE_EMAILS" -gt 0 ]; then
    ISSUES=$((ISSUES + 1))
    echo -e "${RED}❌ Duplicate emails found${NC}"
fi

if [ "$DUPLICATE_USERNAMES" -gt 0 ]; then
    ISSUES=$((ISSUES + 1))
    echo -e "${RED}❌ Duplicate usernames found${NC}"
fi

if [ "$MISSING_EMAIL" -gt 0 ]; then
    ISSUES=$((ISSUES + 1))
    echo -e "${YELLOW}⚠️  Users missing identifiers${NC}"
fi

if [ "$ISSUES" -eq 0 ]; then
    echo -e "${GREEN}✅ Migration verification passed!${NC}"
    exit 0
else
    echo -e "${YELLOW}⚠️  Found $ISSUES issue(s) to review${NC}"
    exit 1
fi
