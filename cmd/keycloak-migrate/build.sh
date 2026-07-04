#!/bin/bash
# 构建 keycloak-migrate 工具 (Windows & Linux)

set -e

cd "$(dirname "$0")/../.."

VERSION=${VERSION:-"1.0.0"}
OUTPUT_DIR="dist"
BINARY_NAME="keycloak-migrate"

mkdir -p "$OUTPUT_DIR"

echo "🔨 Building keycloak-migrate v${VERSION}..."

# Build for Windows (amd64)
echo "  → Building for Windows (amd64)..."
GOOS=windows GOARCH=amd64 go build \
  -ldflags="-s -w" \
  -o "${OUTPUT_DIR}/${BINARY_NAME}-windows-amd64.exe" \
  ./cmd/keycloak-migrate/

# Build for Linux (amd64)
echo "  → Building for Linux (amd64)..."
GOOS=linux GOARCH=amd64 go build \
  -ldflags="-s -w" \
  -o "${OUTPUT_DIR}/${BINARY_NAME}-linux-amd64" \
  ./cmd/keycloak-migrate/

# Build for Linux (arm64)
echo "  → Building for Linux (arm64)..."
GOOS=linux GOARCH=arm64 go build \
  -ldflags="-s -w" \
  -o "${OUTPUT_DIR}/${BINARY_NAME}-linux-arm64" \
  ./cmd/keycloak-migrate/

# Build for macOS (amd64)
echo "  → Building for macOS (amd64)..."
GOOS=darwin GOARCH=amd64 go build \
  -ldflags="-s -w" \
  -o "${OUTPUT_DIR}/${BINARY_NAME}-darwin-amd64" \
  ./cmd/keycloak-migrate/

# Build for macOS (arm64)
echo "  → Building for macOS (arm64)..."
GOOS=darwin GOARCH=arm64 go build \
  -ldflags="-s -w" \
  -o "${OUTPUT_DIR}/${BINARY_NAME}-darwin-arm64" \
  ./cmd/keycloak-migrate/

echo ""
echo "✅ Build complete! Binaries are in ${OUTPUT_DIR}/"
ls -lh "${OUTPUT_DIR}/${BINARY_NAME}"*
