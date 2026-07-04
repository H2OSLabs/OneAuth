#!/bin/bash
# Migrate Keycloak OAuth2 Clients to Hydra
# Usage: ./migrate-keycloak-clients.sh <keycloak-clients.json>

set -e

KEYCLOAK_CLIENTS_JSON="${1:-keycloak-clients.json}"
HYDRA_ADMIN_URL="${HYDRA_ADMIN_URL:-http://localhost:4445}"
DRY_RUN="${DRY_RUN:-false}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

if [ ! -f "$KEYCLOAK_CLIENTS_JSON" ]; then
    echo -e "${RED}Error: File $KEYCLOAK_CLIENTS_JSON not found${NC}"
    echo "Usage: $0 <keycloak-clients.json>"
    echo ""
    echo "Export Keycloak clients with:"
    echo "  curl -X GET 'http://keycloak:8080/admin/realms/{realm}/clients' \\"
    echo "    -H 'Authorization: Bearer \$TOKEN' > keycloak-clients.json"
    exit 1
fi

echo "🔄 Starting Keycloak to Hydra client migration..."
echo "📄 Reading from: $KEYCLOAK_CLIENTS_JSON"
echo "🎯 Hydra Admin URL: $HYDRA_ADMIN_URL"
echo ""

MIGRATED=0
FAILED=0

cat "$KEYCLOAK_CLIENTS_JSON" | jq -c '.[]' | while IFS= read -r client; do
    CLIENT_ID=$(echo "$client" | jq -r '.clientId')
    CLIENT_NAME=$(echo "$client" | jq -r '.name // .clientId')
    CLIENT_SECRET=$(echo "$client" | jq -r '.secret // empty')
    ENABLED=$(echo "$client" | jq -r '.enabled // true')
    
    # 提取重定向 URIs
    REDIRECT_URIS=$(echo "$client" | jq -r '.redirectUris[]?' | tr '\n' ',' | sed 's/,$//')
    
    # 提取 Web Origins (CORS)
    WEB_ORIGINS=$(echo "$client" | jq -r '.webOrigins[]?' | tr '\n' ',' | sed 's/,$//')
    
    # 如果没有配置重定向 URI，跳过
    if [ -z "$REDIRECT_URIS" ]; then
        echo -e "${YELLOW}⚠️  Skipping client '$CLIENT_ID' (no redirect URIs)${NC}"
        continue
    fi
    
    echo "📦 Processing client: $CLIENT_ID"
    
    # 确定 grant types
    GRANT_TYPES="authorization_code,refresh_token"
    
    # 检查是否支持 client credentials
    if echo "$client" | jq -e '.serviceAccountsEnabled == true' > /dev/null; then
        GRANT_TYPES="$GRANT_TYPES,client_credentials"
    fi
    
    # 检查是否支持 implicit flow
    if echo "$client" | jq -e '.implicitFlowEnabled == true' > /dev/null; then
        GRANT_TYPES="$GRANT_TYPES,implicit"
    fi
    
    # 确定 response types
    RESPONSE_TYPES="code"
    if echo "$client" | jq -e '.implicitFlowEnabled == true' > /dev/null; then
        RESPONSE_TYPES="$RESPONSE_TYPES,token,id_token"
    fi
    
    # Scopes
    SCOPES="openid,profile,email,offline_access"
    
    if [ "$DRY_RUN" = "true" ]; then
        echo -e "${YELLOW}[DRY RUN]${NC} Would create Hydra client:"
        echo "  ID: $CLIENT_ID"
        echo "  Name: $CLIENT_NAME"
        echo "  Grant Types: $GRANT_TYPES"
        echo "  Response Types: $RESPONSE_TYPES"
        echo "  Redirect URIs: $REDIRECT_URIS"
        echo "  Web Origins: $WEB_ORIGINS"
        echo ""
        continue
    fi
    
    # 构建 Hydra 客户端 JSON
    HYDRA_CLIENT=$(cat <<EOF
{
  "client_id": "$CLIENT_ID",
  "client_name": "$CLIENT_NAME",
  "client_secret": "$CLIENT_SECRET",
  "grant_types": [$(echo "$GRANT_TYPES" | sed 's/,/","/g' | sed 's/^/"/' | sed 's/$/"/')],
  "response_types": [$(echo "$RESPONSE_TYPES" | sed 's/,/","/g' | sed 's/^/"/' | sed 's/$/"/')],
  "redirect_uris": [$(echo "$REDIRECT_URIS" | sed 's/,/","/g' | sed 's/^/"/' | sed 's/$/"/')],
  "scope": "$SCOPES",
  "token_endpoint_auth_method": "client_secret_post",
  "metadata": {
    "migrated_from_keycloak": true,
    "migration_date": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
    "web_origins": "$WEB_ORIGINS"
  }
}
EOF
)
    
    # 调用 Hydra Admin API
    RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$HYDRA_ADMIN_URL/admin/clients" \
        -H "Content-Type: application/json" \
        -d "$HYDRA_CLIENT")
    
    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    BODY=$(echo "$RESPONSE" | head -n-1)
    
    if [ "$HTTP_CODE" = "201" ] || [ "$HTTP_CODE" = "200" ]; then
        echo -e "${GREEN}✅ Successfully migrated client: $CLIENT_ID${NC}"
        MIGRATED=$((MIGRATED + 1))
    elif [ "$HTTP_CODE" = "409" ]; then
        echo -e "${YELLOW}⚠️  Client already exists: $CLIENT_ID${NC}"
        MIGRATED=$((MIGRATED + 1))
    else
        echo -e "${RED}❌ Failed to migrate client: $CLIENT_ID (HTTP $HTTP_CODE)${NC}"
        echo "   Response: $BODY"
        FAILED=$((FAILED + 1))
    fi
    
    echo ""
done

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📊 Migration Summary"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo -e "${GREEN}✅ Migrated: $MIGRATED${NC}"
echo -e "${RED}❌ Failed: $FAILED${NC}"
echo ""

if [ "$DRY_RUN" = "true" ]; then
    echo -e "${YELLOW}This was a dry run. To perform actual migration, run:${NC}"
    echo "  DRY_RUN=false $0 $KEYCLOAK_CLIENTS_JSON"
fi
