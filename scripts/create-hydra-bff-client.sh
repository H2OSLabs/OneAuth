#!/bin/bash
set -euo pipefail

HYDRA_ADMIN_URL=${HYDRA_ADMIN_URL:-http://localhost:4445}
CLIENT_NAME=${CLIENT_NAME:-"OneAuth BFF Service"}
SCOPE=${SCOPE:-"introspection offline"}

echo "Creating confidential Hydra client for backend token introspection ..."

BODY=$(cat <<EOF
{
  "client_name": "${CLIENT_NAME}",
  "grant_types": ["client_credentials"],
  "response_types": ["token"],
  "scope": "${SCOPE}",
  "token_endpoint_auth_method": "client_secret_post"
}
EOF
)

RESP=$(curl -s -X POST "${HYDRA_ADMIN_URL}/admin/clients" \
  -H "Content-Type: application/json" \
  -d "${BODY}")

if echo "${RESP}" | grep -q '"client_secret"'; then
  echo "Client created successfully (store credentials securely!):"
  echo "${RESP}"
else
  echo "Failed to create client:"
  echo "${RESP}"
  exit 1
fi
