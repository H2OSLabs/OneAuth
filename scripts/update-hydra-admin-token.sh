#!/usr/bin/env bash
set -euo pipefail

HYDRA_PUBLIC_URL="${HYDRA_PUBLIC_URL:-}"
HYDRA_ADMIN_CLIENT_ID="${HYDRA_ADMIN_CLIENT_ID:-}"
HYDRA_ADMIN_CLIENT_SECRET="${HYDRA_ADMIN_CLIENT_SECRET:-}"
SCOPE="${HYDRA_ADMIN_SCOPE:-hydra.admin}"
ENV_FILE="${ENV_FILE:-.env.local}"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --hydra-public)
      HYDRA_PUBLIC_URL="$2"
      shift 2
      ;;
    --client-id)
      HYDRA_ADMIN_CLIENT_ID="$2"
      shift 2
      ;;
    --client-secret)
      HYDRA_ADMIN_CLIENT_SECRET="$2"
      shift 2
      ;;
    --scope)
      SCOPE="$2"
      shift 2
      ;;
    --env-file)
      ENV_FILE="$2"
      shift 2
      ;;
    *)
      echo "Unknown option: $1"
      exit 1
      ;;
  esac
done

if [[ -z "$HYDRA_PUBLIC_URL" ]]; then
  echo "HYDRA_PUBLIC_URL is required (env or --hydra-public)"
  exit 1
fi
if [[ -z "$HYDRA_ADMIN_CLIENT_ID" ]]; then
  echo "HYDRA_ADMIN_CLIENT_ID is required (env or --client-id)"
  exit 1
fi
if [[ -z "$HYDRA_ADMIN_CLIENT_SECRET" ]]; then
  echo "HYDRA_ADMIN_CLIENT_SECRET is required (env or --client-secret)"
  exit 1
fi
if [[ ! -f "$ENV_FILE" ]]; then
  echo "Env file '$ENV_FILE' not found"
  exit 1
fi

TOKEN_ENDPOINT="${HYDRA_PUBLIC_URL%/}/oauth2/token"
BODY="grant_type=client_credentials&client_id=$(python - <<PY
import urllib.parse
print(urllib.parse.quote('''${HYDRA_ADMIN_CLIENT_ID}'''))
PY
)&client_secret=$(python - <<PY
import urllib.parse
print(urllib.parse.quote('''${HYDRA_ADMIN_CLIENT_SECRET}'''))
PY
)&scope=$(python - <<PY
import urllib.parse
print(urllib.parse.quote('''${SCOPE}'''))
PY
)"

echo "Requesting admin token from $TOKEN_ENDPOINT ..."
RESPONSE=$(curl -sS -X POST "$TOKEN_ENDPOINT" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "$BODY")

ACCESS_TOKEN=$(echo "$RESPONSE" | jq -r '.access_token // empty')

if [[ -z "$ACCESS_TOKEN" || "$ACCESS_TOKEN" == "null" ]]; then
  echo "Failed to fetch access token. Raw response:"
  echo "$RESPONSE"
  exit 1
fi

echo "Token acquired. Updating $ENV_FILE ..."
if grep -q '^HYDRA_ADMIN_TOKEN=' "$ENV_FILE"; then
  sed -i.bak "s|^HYDRA_ADMIN_TOKEN=.*|HYDRA_ADMIN_TOKEN=$ACCESS_TOKEN|" "$ENV_FILE"
else
  {
    echo ""
    echo "# Updated on $(date '+%Y-%m-%d %H:%M:%S')"
    echo "HYDRA_ADMIN_TOKEN=$ACCESS_TOKEN"
  } >> "$ENV_FILE"
fi
echo "Done. Restart OneAuth to reload env variables."
