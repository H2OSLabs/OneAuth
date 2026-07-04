# Keycloak Migrate 构建脚本
# 用法: make [target]

BINARY_NAME=keycloak-migrate
VERSION=1.0.0
BUILD_DIR=../../dist
LDFLAGS=-ldflags="-s -w -X main.version=$(VERSION)"

# 默认目标
.PHONY: all
all: build

# 构建当前平台
.PHONY: build
build:
	@echo "🔨 Building $(BINARY_NAME) for current platform..."
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) .
	@echo "✅ Built: $(BUILD_DIR)/$(BINARY_NAME)"

# 构建所有平台
.PHONY: build-all
build-all: build-windows build-linux build-darwin
	@echo "✅ All platforms built successfully!"
	@ls -lh $(BUILD_DIR)/$(BINARY_NAME)*

# 构建 Windows
.PHONY: build-windows
build-windows:
	@echo "🔨 Building for Windows (amd64)..."
	@mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe .
	@echo "✅ Built: $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe"

# 构建 Linux
.PHONY: build-linux
build-linux: build-linux-amd64 build-linux-arm64

.PHONY: build-linux-amd64
build-linux-amd64:
	@echo "🔨 Building for Linux (amd64)..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 .
	@echo "✅ Built: $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64"

.PHONY: build-linux-arm64
build-linux-arm64:
	@echo "🔨 Building for Linux (arm64)..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 .
	@echo "✅ Built: $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64"

# 构建 macOS
.PHONY: build-darwin
build-darwin: build-darwin-amd64 build-darwin-arm64

.PHONY: build-darwin-amd64
build-darwin-amd64:
	@echo "🔨 Building for macOS (amd64)..."
	@mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 .
	@echo "✅ Built: $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64"

.PHONY: build-darwin-arm64
build-darwin-arm64:
	@echo "🔨 Building for macOS (arm64)..."
	@mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 .
	@echo "✅ Built: $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64"

# 清理构建产物
.PHONY: clean
clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -f $(BUILD_DIR)/$(BINARY_NAME)*
	@echo "✅ Cleaned"

# 显示帮助
.PHONY: help
help:
	@echo "Keycloak Migrate 构建脚本"
	@echo ""
	@echo "用法: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  build          构建当前平台 (默认)"
	@echo "  build-all      构建所有平台 (Windows/Linux/macOS)"
	@echo "  build-windows  构建 Windows (amd64)"
	@echo "  build-linux    构建 Linux (amd64 + arm64)"
	@echo "  build-darwin   构建 macOS (amd64 + arm64)"
	@echo "  clean          清理构建产物"
	@echo "  help           显示此帮助"
	@echo ""
	@echo "构建产物位于: $(BUILD_DIR)/"
