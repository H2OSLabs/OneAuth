#!/bin/bash
# 创建 Hydra OIDC 客户端（用于 Kratos 通过 Hydra 接入 WeChat）
set -e

HYDRA_ADMIN_URL=${HYDRA_ADMIN_URL:-http://localhost:4445}
REDIRECT_URI=${REDIRECT_URI:-http://localhost:8081/self-service/methods/oidc/callback/wechat}
CLIENT_NAME=${CLIENT_NAME:-Wechat Broker}
SCOPE=${SCOPE:-openid profile}

echo "Creating Hydra client for Kratos WeChat (broker) ..."

BODY=$(cat <<EOF
{
  "client_name": "${CLIENT_NAME}",
  "grant_types": ["authorization_code", "refresh_token"],
  "response_types": ["code"],
  "scope": "${SCOPE}",
  "redirect_uris": ["${REDIRECT_URI}"],
  "token_endpoint_auth_method": "client_secret_post"
}
EOF
)

RESP=$(curl -s -X POST "${HYDRA_ADMIN_URL}/admin/clients" -H 'Content-Type: application/json' -d "${BODY}")
if echo "$RESP" | grep -q 'client_id'; then
  CID=$(echo "$RESP" | grep -o '"client_id":"[^"]*"' | cut -d'"' -f4)
  CSEC=$(echo "$RESP" | grep -o '"client_secret":"[^"]*"' | cut -d'"' -f4)
  echo "Client ID: $CID"
  echo "Client Secret: $CSEC"
  echo "$RESP" > "hydra-wechat-client-${CID}.json"
  echo "✅ Hydra WeChat client created. Update kratos.local.yml with client_id/client_secret."
else
  echo "❌ Failed to create client"
  echo "$RESP"
  exit 1
fi
