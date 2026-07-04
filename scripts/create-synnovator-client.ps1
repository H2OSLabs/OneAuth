# Create OAuth2 Client for Synnovator Collection (PowerShell)
# 
# This script creates a Hydra OAuth2 client for the Synnovator Collection application

$HYDRA_ADMIN_URL = if ($env:HYDRA_ADMIN_URL) { $env:HYDRA_ADMIN_URL } else { "http://localhost:4445" }
$CLIENT_ID = if ($env:SYNNOVATOR_CLIENT_ID) { $env:SYNNOVATOR_CLIENT_ID } else { "synnovator-web" }

Write-Host "======================================"
Write-Host "Creating Synnovator OAuth2 Client"
Write-Host "======================================"
Write-Host ""
Write-Host "Hydra Admin URL: $HYDRA_ADMIN_URL"
Write-Host "Client ID: $CLIENT_ID"
Write-Host ""

# Create the OAuth2 client
docker exec hydra `
  hydra create oauth2-client `
    --endpoint $HYDRA_ADMIN_URL `
    --id $CLIENT_ID `
    --name "Synnovator Web Application" `
    --grant-types authorization_code,refresh_token `
    --response-types code `
    --scope openid,profile,email,phone,offline `
    --redirect-uris "http://localhost:3000/auth/callback,http://localhost:5173/auth/callback,https://syntrust.example.com/auth/callback,https://synnovator.example.com/auth/callback" `
    --token-endpoint-auth-method client_secret_post `
    --format json

Write-Host ""
Write-Host "======================================"
Write-Host "✅ Client created successfully!"
Write-Host "======================================"
Write-Host ""
Write-Host "⚠️  IMPORTANT: Save the client_secret from above output!"
Write-Host ""
Write-Host "Next steps:"
Write-Host "1. Copy the client_secret from the output above"
Write-Host "2. Add it to backend .env file:"
Write-Host "   OAUTH_CLIENT_ID=$CLIENT_ID"
Write-Host "   OAUTH_CLIENT_SECRET=<paste_secret_here>"
Write-Host ""
Write-Host "3. Update backend config/runtime.exs with Hydra URLs"
Write-Host "4. Restart the backend service"
Write-Host ""
