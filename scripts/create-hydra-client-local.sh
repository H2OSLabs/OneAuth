#!/bin/bash
#
# Create a single Hydra OAuth2 client for local dev (no docker).
# Updates .env.local with CLIENT_ID/CLIENT_SECRET (if issued).
#
# Example:
#   ./scripts/create-hydra-client-local.sh \
#     --id oneauth-web \
#     --name "OneAuth Web" \
#     --redirect-uris "http://localhost:8081/callback" \
#     --grant-types "authorization_code,refresh_token" \
#     --response-types "code" \
#     --scope "openid profile email offline" \
#     --token-endpoint-auth-method "none" \
#     --skip-consent

set -euo pipefail

HYDRA_ADMIN_URL="http://localhost:4445"
ENV_FILE=".env.local"
GRANT_TYPES="authorization_code,refresh_token"
RESPONSE_TYPES="code"
SCOPE="openid profile email offline"
TOKEN_AUTH_METHOD="none"
SKIP_CONSENT=false
RECREATE=false
DRY_RUN=false
CLIENT_ID=""
CLIENT_NAME=""
REDIRECT_URIS=""

usage() {
  cat <<EOF
Usage:
  $0 --id <client_id> --name <client_name> --redirect-uris <uri1,uri2,...> [options]

Required:
  --id                       Client ID
  --name                     Client name
  --redirect-uris            Comma-separated redirect URIs

Options:
  --grant-types              Comma-separated grant types (default: $GRANT_TYPES)
  --response-types           Comma-separated response types (default: $RESPONSE_TYPES)
  --scope                    Space-separated scope (default: "$SCOPE")
  --token-endpoint-auth-method  Token endpoint auth method (default: $TOKEN_AUTH_METHOD)
  --skip-consent             Set skip_consent=true
  --recreate                 Delete existing client before creation
  --dry-run                  Print command without executing
  --endpoint                 Hydra admin endpoint (default: $HYDRA_ADMIN_URL)
  --env-file                 Env file to update (default: $ENV_FILE)
  -h, --help                 Show help
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --id)
      CLIENT_ID="$2"; shift 2;;
    --name)
      CLIENT_NAME="$2"; shift 2;;
    --redirect-uris)
      REDIRECT_URIS="$2"; shift 2;;
    --grant-types)
      GRANT_TYPES="$2"; shift 2;;
    --response-types)
      RESPONSE_TYPES="$2"; shift 2;;
    --scope)
      SCOPE="$2"; shift 2;;
    --token-endpoint-auth-method)
      TOKEN_AUTH_METHOD="$2"; shift 2;;
    --skip-consent)
      SKIP_CONSENT=true; shift;;
    --recreate)
      RECREATE=true; shift;;
    --dry-run)
      DRY_RUN=true; shift;;
    --endpoint)
      HYDRA_ADMIN_URL="$2"; shift 2;;
    --env-file)
      ENV_FILE="$2"; shift 2;;
    -h|--help)
      usage; exit 0;;
    *)
      echo "Unknown option: $1" >&2
      usage; exit 1;;
  esac
done

if [[ -z "$CLIENT_ID" || -z "$CLIENT_NAME" || -z "$REDIRECT_URIS" ]]; then
  echo "Missing required arguments." >&2
  usage
  exit 1
fi

HYDRA_CMD=""
if [ -f "bin/hydra" ]; then
  HYDRA_CMD="./bin/hydra"
elif [ -f "bin/hydra.exe" ]; then
  HYDRA_CMD="./bin/hydra.exe"
elif command -v hydra >/dev/null 2>&1; then
  HYDRA_CMD="hydra"
fi

if [ -z "$HYDRA_CMD" ]; then
  echo "hydra CLI not found. Put hydra binary in ./bin or install it." >&2
  exit 1
fi

if ! curl -s "$HYDRA_ADMIN_URL/health/ready" >/dev/null 2>&1; then
  echo "Hydra is not ready at $HYDRA_ADMIN_URL" >&2
  exit 1
fi

if $HYDRA_CMD get client "$CLIENT_ID" --endpoint "$HYDRA_ADMIN_URL" >/dev/null 2>&1; then
  if $RECREATE; then
    echo "Client exists. Deleting: $CLIENT_ID"
    $HYDRA_CMD delete client "$CLIENT_ID" --endpoint "$HYDRA_ADMIN_URL" >/dev/null 2>&1
  else
    echo "Client already exists. Use --recreate to replace."
    exit 0
  fi
fi

cmd="$HYDRA_CMD create client \
  --endpoint $HYDRA_ADMIN_URL \
  --id '$CLIENT_ID' \
  --name '$CLIENT_NAME' \
  --grant-type '$GRANT_TYPES' \
  --response-type '$RESPONSE_TYPES' \
  --redirect-uri '$REDIRECT_URIS' \
  --scope '$SCOPE' \
  --token-endpoint-auth-method '$TOKEN_AUTH_METHOD'"

if $SKIP_CONSENT; then
  cmd="$cmd --skip-consent"
fi

cmd="$cmd --format json"

if $DRY_RUN; then
  echo "DRY RUN: $cmd"
  exit 0
fi

create_output=$(eval "$cmd" 2>&1)
if [ $? -ne 0 ]; then
  echo "Failed to create client:" >&2
  echo "$create_output" >&2
  exit 1
fi

echo "$create_output"

client_secret=$(echo "$create_output" | jq -r '.client_secret // empty' 2>/dev/null)
if [ -z "$client_secret" ]; then
  client_secret=$(echo "$create_output" | grep -o '"client_secret":"[^"]*"' | cut -d'"' -f4)
fi

if [ ! -f "$ENV_FILE" ]; then
  touch "$ENV_FILE"
fi

env_prefix=$(echo "$CLIENT_ID" | tr '[:lower:]-' '[:upper:]_')

if grep -q "^${env_prefix}_CLIENT_ID=" "$ENV_FILE"; then
  sed -i '' "s|^${env_prefix}_CLIENT_ID=.*|${env_prefix}_CLIENT_ID=$CLIENT_ID|" "$ENV_FILE"
else
  echo "${env_prefix}_CLIENT_ID=$CLIENT_ID" >> "$ENV_FILE"
fi

if [ -n "$client_secret" ] && [ "$client_secret" != "null" ]; then
  if grep -q "^${env_prefix}_CLIENT_SECRET=" "$ENV_FILE"; then
    sed -i '' "s|^${env_prefix}_CLIENT_SECRET=.*|${env_prefix}_CLIENT_SECRET=$client_secret|" "$ENV_FILE"
  else
    echo "${env_prefix}_CLIENT_SECRET=$client_secret" >> "$ENV_FILE"
  fi
  echo "Updated $ENV_FILE: ${env_prefix}_CLIENT_ID and ${env_prefix}_CLIENT_SECRET"
else
  echo "Updated $ENV_FILE: ${env_prefix}_CLIENT_ID (no client_secret)"
fi
