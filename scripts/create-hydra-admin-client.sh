#!/bin/bash
set -euo pipefail

HYDRA_ADMIN_URL=${HYDRA_ADMIN_URL:-http://localhost:4445}
CLIENT_ID=${CLIENT_ID:-oneauth-admin}
CLIENT_SECRET=${CLIENT_SECRET:-$(openssl rand -base64 24 | tr -d '=+/')}
SCOPE=${SCOPE:-hydra.admin}

echo "Creating Hydra admin client..."

BODY=$(cat <<EOF
{
  "client_id": "${CLIENT_ID}",
  "client_secret": "${CLIENT_SECRET}",
  "grant_types": ["client_credentials"],
  "response_types": ["token"],
  "scope": "${SCOPE}",
  "token_endpoint_auth_method": "client_secret_post"
}
EOF
)

RESPONSE=$(curl -s -X POST "${HYDRA_ADMIN_URL}/admin/clients" \
  -H "Content-Type: application/json" \
  -d "${BODY}")

if echo "$RESPONSE" | grep -q '"client_id"'; then
  echo "Client created successfully:"
  echo "$RESPONSE"
  echo ""
  echo "Store these secrets (DO NOT COMMIT):"
  echo "  HYDRA_ADMIN_CLIENT_ID=${CLIENT_ID}"
  echo "  HYDRA_ADMIN_CLIENT_SECRET=${CLIENT_SECRET}"
else
  echo "Failed to create client:"
  echo "$RESPONSE"
  exit 1
fi
