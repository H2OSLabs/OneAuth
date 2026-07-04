#!/bin/bash
# Build OneAuth docker image (backend + embedded web)
set -e

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

# 1. Build local binaries/assets if needed
bash ./scripts/build-all.sh

# 2. Build docker image
IMAGE_NAME=${ONEAUTH_IMAGE_NAME:-oneauth/one-auth}
IMAGE_TAG=${ONEAUTH_IMAGE_TAG:-latest}

echo "Building Docker image: $IMAGE_NAME:$IMAGE_TAG"
docker build -t "$IMAGE_NAME:$IMAGE_TAG" -f Dockerfile .

echo "Done."
