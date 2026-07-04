# Dockerfile - OneAuth Multi-Stage Build
# Stage 1: 构建前端
# Stage 2: 编译 Go 后端
# Stage 3: 运行时镜像

# ============================================
# Stage 1: 前端构建
# ============================================
FROM registry.synnovator.com/node:24 AS frontend-builder

WORKDIR /app/web

# 复制前端依赖文件（只复制 package.json，不复制 package-lock.json）
COPY web/package.json ./

# 彻底清除所有 npm 配置并强制使用官方源
RUN npm config delete registry || true && \
    rm -f /root/.npmrc /etc/npmrc /usr/etc/npmrc && \
    npm config set registry https://registry.npmjs.org/ && \
    npm config get registry

# 安装依赖（不使用 package-lock.json，让 npm 从官方源重新解析依赖）
RUN npm install --legacy-peer-deps

# 复制前端源码
COPY web/ ./

# 构建前端
RUN npm run build

# ============================================
# Stage 2: Go 后端构建
# ============================================
FROM registry.synnovator.com/golang:1.25.2-trixie AS backend-builder

# 安装构建工具（Debian 使用 apt-get）
RUN apt-get update && \
    apt-get install -y --no-install-recommends git ca-certificates && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /app

# 配置 Go 代理（使用阿里云镜像）
ENV GOPROXY=https://mirrors.aliyun.com/goproxy/,direct
ENV GOSUMDB=off

# 复制 Go 模块文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源码
COPY cmd/ cmd/
COPY internal/ internal/

# 复制前端构建产物到 embed 目录（vite 配置输出到 ../cmd/one-auth/embed/dist）
COPY --from=frontend-builder /app/cmd/one-auth/embed/dist/ cmd/one-auth/embed/dist/

# 编译 Go 应用
WORKDIR /app/cmd/one-auth
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/bin/one-auth .

# ============================================
# Stage 3: 运行时镜像
# ============================================
FROM registry.synnovator.com/alpine:3.22.2

# 安装 ca-certificates 和 timezone 数据
RUN apk add --no-cache ca-certificates tzdata

# 创建非 root 用户
RUN addgroup -g 1001 oneauth && \
    adduser -D -u 1001 -G oneauth oneauth

# 设置工作目录
WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=backend-builder /app/bin/one-auth /app/one-auth

# 设置权限
RUN chown -R oneauth:oneauth /app

# 切换到非 root 用户
USER oneauth

# 暴露端口
EXPOSE 80 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# 启动应用
ENTRYPOINT ["/app/one-auth"]
