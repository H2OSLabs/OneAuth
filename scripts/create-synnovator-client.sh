#!/bin/bash
#
# Create OAuth2 Client for Synnovator Collection
# 
# This script creates a Hydra OAuth2 client for the Synnovator Collection application
# with the appropriate grant types, scopes, and redirect URIs.
#

echo "======================================"
echo "Creating Synnovator OAuth2 Client"
echo "======================================"
echo ""
echo "Hydra Admin URL: $HYDRA_ADMIN_URL"
echo "Client ID: $CLIENT_ID"
echo ""
docker exec hydra \
echo ""
echo "======================================"
echo "✅ Client created successfully!"
echo "======================================"
echo ""
echo "⚠️  IMPORTANT: Save the client_secret from above output!"
echo ""
echo "Next steps:"
echo "1. Copy the client_secret from the output above"
echo "2. Add it to backend .env file:"
echo "   OAUTH_CLIENT_ID=$CLIENT_ID"
echo "   OAUTH_CLIENT_SECRET=<paste_secret_here>"
echo ""
echo "3. Update backend config/runtime.exs with Hydra URLs"
echo "4. Restart the backend service"
echo ""

set -e

HYDRA_ADMIN_URL="${HYDRA_ADMIN_URL:-http://localhost:4445}"
CLIENT_ID="${SYNNOVATOR_CLIENT_ID:-synnovator-web}"
CLIENT_NAME="${CLIENT_NAME:-Synnovator Web Application}"
SCOPE="${SCOPE:-openid profile email phone offline}"
REDIRECT_URIS="${REDIRECT_URIS:-http://localhost:3000/auth/callback,http://localhost:5173/auth/callback,https://syntrust.example.com/auth/callback,https://synnovator.example.com/auth/callback}"

echo "======================================"
echo "Creating Synnovator OAuth2 Client"
echo "======================================"
echo ""
echo "Hydra Admin URL: $HYDRA_ADMIN_URL"
echo "Client ID: $CLIENT_ID"
echo ""

# Convert comma-separated redirect URIs to JSON array
IFS=',' read -ra ADDR <<< "$REDIRECT_URIS"
REDIRECT_JSON=$(printf '"%s",' "${ADDR[@]}")
REDIRECT_JSON="[${REDIRECT_JSON%,}]"

BODY=$(cat <<EOF
{
  "client_id": "$CLIENT_ID",
  "client_name": "$CLIENT_NAME",
  "grant_types": ["authorization_code", "refresh_token"],
  "response_types": ["code"],
  "scope": "$SCOPE",
  "redirect_uris": $REDIRECT_JSON,
  "token_endpoint_auth_method": "client_secret_post"
}
EOF
)

RESP=$(curl -s -X POST "$HYDRA_ADMIN_URL/admin/clients" -H "Content-Type: application/json" -d "$BODY")
if echo "$RESP" | grep -q 'client_id'; then
  CID=$(echo "$RESP" | grep -o '"client_id":"[^\"]*"' | cut -d'"' -f4)
  CSEC=$(echo "$RESP" | grep -o '"client_secret":"[^\"]*"' | cut -d'"' -f4)
  echo "Client ID: $CID"
  echo "Client Secret: $CSEC"
  echo "$RESP" > "hydra-synnovator-client-${CID}.json"
  echo "✅ Hydra Synnovator client created. Update .env with client_id/client_secret."
else
  echo "❌ Failed to create client"
  echo "$RESP"
  exit 1
fi
