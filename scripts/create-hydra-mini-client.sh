#!/bin/bash
set -euo pipefail

HYDRA_ADMIN_URL=${HYDRA_ADMIN_URL:-http://localhost:4445}
CLIENT_ID=${CLIENT_ID:-oneauth-wechat-mini}
CLIENT_NAME=${CLIENT_NAME:-"OneAuth WeChat Mini"}
REDIRECT_URI=${REDIRECT_URI:-https://oneauth.local/oauth/native/callback}
SCOPE=${SCOPE:-"openid profile offline"}

echo "Creating public Hydra client for WeChat mini program (${CLIENT_ID}) ..."

BODY=$(cat <<EOF
{
  "client_id": "${CLIENT_ID}",
  "client_name": "${CLIENT_NAME}",
  "grant_types": ["authorization_code", "refresh_token"],
  "response_types": ["code"],
  "scope": "${SCOPE}",
  "redirect_uris": ["${REDIRECT_URI}"],
  "token_endpoint_auth_method": "none",
  "public": true
}
EOF
)

RESP=$(curl -s -X POST "${HYDRA_ADMIN_URL}/admin/clients" \
  -H "Content-Type: application/json" \
  -d "${BODY}")

if echo "${RESP}" | grep -q '"client_id"'; then
  echo "Client created successfully:"
  echo "${RESP}"
else
  echo "Failed to create client:"
  echo "${RESP}"
  exit 1
fi
