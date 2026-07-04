#!/bin/bash
#
# Create a single Hydra OAuth2 client with parameters.
# Uses docker compose + hydra CLI (same approach as init-hydra-clients.sh).
#
# Example:
#   ./create-hydra-client.sh \
#     --id oneauth-web \
#     --name "OneAuth Web" \
#     --redirect-uris "https://example.com/callback,http://localhost:8081/callback" \
#     --grant-types "authorization_code,refresh_token" \
#     --response-types "code" \
#     --scope "openid profile email offline" \
#     --token-endpoint-auth-method "none" \
#     --skip-consent

set -euo pipefail

SERVICE_NAME="hydra"
ADMIN_ENDPOINT="http://localhost:4445"
REDIRECT_URIS=()
GRANT_TYPES="authorization_code,refresh_token"
RESPONSE_TYPES="code"
SCOPE="openid profile email offline"
TOKEN_AUTH_METHOD="none"
SKIP_CONSENT=false
RECREATE=false
DRY_RUN=false
CLIENT_ID=""
CLIENT_NAME=""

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
  --endpoint                 Hydra admin endpoint (default: $ADMIN_ENDPOINT)
  --service                  Docker compose service name (default: $SERVICE_NAME)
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
      IFS=',' read -r -a REDIRECT_URIS <<< "$2"; shift 2;;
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
      ADMIN_ENDPOINT="$2"; shift 2;;
    --service)
      SERVICE_NAME="$2"; shift 2;;
    -h|--help)
      usage; exit 0;;
    *)
      echo "Unknown option: $1" >&2
      usage; exit 1;;
  esac
done

if [[ -z "$CLIENT_ID" || -z "$CLIENT_NAME" || ${#REDIRECT_URIS[@]} -eq 0 ]]; then
  echo "Missing required arguments." >&2
  usage
  exit 1
fi

if ! command -v docker >/dev/null 2>&1; then
  echo "docker not found" >&2
  exit 1
fi

if ! docker compose version >/dev/null 2>&1; then
  echo "docker compose not found" >&2
  exit 1
fi

if docker compose exec -T "$SERVICE_NAME" hydra get client "$CLIENT_ID" --endpoint "$ADMIN_ENDPOINT" >/dev/null 2>&1; then
  if $RECREATE; then
    echo "Client exists. Deleting: $CLIENT_ID"
    docker compose exec -T "$SERVICE_NAME" hydra delete client "$CLIENT_ID" --endpoint "$ADMIN_ENDPOINT" >/dev/null
  else
    echo "Client already exists. Use --recreate to replace."
    exit 0
  fi
fi

redirect_args=()
for uri in "${REDIRECT_URIS[@]}"; do
  redirect_args+=(--redirect-uri "$uri")
done

cmd=(
  docker compose exec -T "$SERVICE_NAME" hydra create client
  --endpoint "$ADMIN_ENDPOINT"
  --id "$CLIENT_ID"
  --name "$CLIENT_NAME"
  --grant-type "$GRANT_TYPES"
  --response-type "$RESPONSE_TYPES"
  "${redirect_args[@]}"
  --scope "$SCOPE"
  --token-endpoint-auth-method "$TOKEN_AUTH_METHOD"
  --format json
)

if $SKIP_CONSENT; then
  cmd+=(--skip-consent)
fi

if $DRY_RUN; then
  printf 'DRY RUN: %q ' "${cmd[@]}"
  echo ""
  exit 0
fi

create_output="$("${cmd[@]}" 2>&1)" || {
  echo "Failed to create client:" >&2
  echo "$create_output" >&2
  exit 1
}

echo "$create_output"
