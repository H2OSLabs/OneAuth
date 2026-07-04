#!/bin/bash
# 创建 Hydra Web 应用 OAuth2 Client
# 用于 Web 端 (synnovator-collection/frontend) OAuth2 授权码流程

set -e

HYDRA_ADMIN_URL=${HYDRA_ADMIN_URL:-http://localhost:4445}
CLIENT_ID=${CLIENT_ID:-oneauth-web}
REDIRECT_URI=${REDIRECT_URI:-http://localhost:3000/callback}

echo "========================================="
echo "Creating Hydra OAuth2 Client for Web"
echo "========================================="
echo ""
echo "Configuration:"
echo "  HYDRA_ADMIN_URL: $HYDRA_ADMIN_URL"
echo "  CLIENT_ID:       $CLIENT_ID"
echo "  REDIRECT_URI:    $REDIRECT_URI"
echo ""

# 检查 hydra 命令
if ! command -v ./bin/hydra &> /dev/null; then
    echo "❌ Error: hydra binary not found at ./bin/hydra"
    echo "Please run: make download-hydra"
    exit 1
fi

# 创建 OAuth2 Client
echo "Creating OAuth2 client..."
./bin/hydra create client \
  --endpoint "$HYDRA_ADMIN_URL" \
  --name "OneAuth Web Application" \
  --client-id "$CLIENT_ID" \
  --grant-types authorization_code,refresh_token \
  --response-types code \
  --scope openid,profile,email,offline \
  --redirect-uris "$REDIRECT_URI" \
  --token-endpoint-auth-method none \
  --format json

echo ""
echo "✅ Web Client created successfully!"
echo ""
echo "========================================="
echo "Next Steps"
echo "========================================="
echo ""
echo "1. Update Frontend .env file:"
echo "   VITE_OAUTH_CLIENT_ID=$CLIENT_ID"
echo "   VITE_OAUTH_REDIRECT_URI=$REDIRECT_URI"
echo ""
echo "2. Update OneAuth .env file:"
echo "   WEB_OAUTH_CLIENT_ID=$CLIENT_ID"
echo ""
echo "3. Start the services:"
echo "   docker-compose up -d"
echo ""
echo "4. Test OAuth2 login:"
echo "   http://localhost:3000/login"
echo ""
