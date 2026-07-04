#!/bin/bash
# Deploy OneAuth + Kratos + Hydra via docker-compose
set -e

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

ENVIRONMENT=${1:-dev}  # dev | test | prod

echo "Using environment: $ENVIRONMENT"

# For prod, assume external Postgres; for test/dev, can use compose Postgres
if [ "$ENVIRONMENT" = "prod" ]; then
  echo "Production mode: expecting external Postgres DSN via KRATOS_DSN/HYDRA_DSN env vars."
else
  echo "Non-prod mode: docker-compose Postgres enabled (service: postgres)."
fi

# Up services
export COMPOSE_PROJECT_NAME=${COMPOSE_PROJECT_NAME:-oneauth}
docker compose up -d --build

echo "Services are starting. Use 'docker compose ps' to check status."
