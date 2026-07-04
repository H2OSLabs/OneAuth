#!/bin/bash
# 拉取 ARM64 架构的 Docker 镜像，并可选推送到目标仓库
set -e

ENV_FILE=${1:-.env.image}

echo ">>> 使用配置文件: $ENV_FILE"

if [ ! -f "$ENV_FILE" ]; then
  echo "❌ 找不到配置文件: $ENV_FILE"
  echo "   请先创建，例如拷贝 .env.image.sample:"
  echo "   cp .env.image.sample .env.image"
  exit 1
fi

# 载入配置（忽略注释与空行）
set -a
# shellcheck disable=SC1090
source <(grep -v '^[[:space:]]*#' "$ENV_FILE" | grep -v '^[[:space:]]*$')
set +a

IMAGE_SOURCES_FILE="${IMAGE_SOURCES_FILE:-image-sources.txt}"

if [ ! -f "$IMAGE_SOURCES_FILE" ]; then
  echo "❌ 未找到镜像列表文件: $IMAGE_SOURCES_FILE"
  echo "   请创建文件并按行写入镜像，例如:"
  echo "   oryd/kratos:v25.4.0"
  echo "   oryd/hydra:v25.4.0"
  exit 1
fi

PUSH_ENABLED="${IMAGE_PUSH_ENABLED:-false}"
PUSH_CONFIRM="${IMAGE_PUSH_CONFIRM:-true}"
TARGET_REGISTRY="${TARGET_REGISTRY:-}"  # 例如: registry.example.com/oneauth
TARGET_TAG="${IMAGE_TARGET_TAG:-}"      # 可选
PLATFORM="linux/arm64"

echo "----------------------------------------"
echo "镜像列表文件: $IMAGE_SOURCES_FILE"
echo "目标架构:     $PLATFORM"
echo "目标仓库前缀: ${TARGET_REGISTRY:-<未配置，不推送>}"
echo "统一目标 tag: ${TARGET_TAG:-<沿用源 tag>}"
echo "推送开关:     $PUSH_ENABLED"
echo "推送确认:     $PUSH_CONFIRM"
echo "----------------------------------------"

while IFS= read -r line; do
  IMAGE_SOURCE="$(echo "$line" | sed 's/[[:space:]]*$//')"
  # 跳过空行和注释
  if [[ -z "$IMAGE_SOURCE" || "$IMAGE_SOURCE" =~ ^# ]]; then
    continue
  fi

  echo ""
  echo "===== 处理镜像: $IMAGE_SOURCE (arm64) ====="

  echo ">>> 拉取 ARM64 镜像: $IMAGE_SOURCE"
  docker pull --platform "$PLATFORM" "$IMAGE_SOURCE"

  if [ "$PUSH_ENABLED" != "true" ]; then
    echo "IMAGE_PUSH_ENABLED != true，不推送该镜像。"
    continue
  fi

  if [ -z "$TARGET_REGISTRY" ]; then
    echo "未配置 TARGET_REGISTRY，不推送该镜像。"
    continue
  fi

  # 解析源镜像名和 tag
  SOURCE_TAG="${IMAGE_SOURCE##*:}"
  SOURCE_REPO_WITH_NS="${IMAGE_SOURCE%%:*}"   # 例如 docker.xuanyuan.me/library/alpine 或 oryd/hydra

  # 标准化仓库路径: 去掉 registry 前缀, 并去掉可选的 leading "library/"
  # 1) 拆分 registry 与路径
  if [[ "$SOURCE_REPO_WITH_NS" == */* ]]; then
    REGISTRY_PART="${SOURCE_REPO_WITH_NS%%/*}"
    REPO_PATH="${SOURCE_REPO_WITH_NS#*/}"
  else
    REGISTRY_PART=""
    REPO_PATH="$SOURCE_REPO_WITH_NS"
  fi

  # 2) 判断 REGISTRY_PART 是否为 registry (含点/冒号或 localhost)
  if [[ "$REGISTRY_PART" == *.* || "$REGISTRY_PART" == *:* || "$REGISTRY_PART" == "localhost" ]]; then
    NORMALIZED_REPO="$REPO_PATH"
  else
    NORMALIZED_REPO="$SOURCE_REPO_WITH_NS"
  fi

  # 3) 去掉可选的 leading "library/" (Docker Hub 官方命名常用前缀)
  if [[ "$NORMALIZED_REPO" == library/* ]]; then
    NORMALIZED_REPO="${NORMALIZED_REPO#library/}"
  fi

  # 目标镜像仓库 = 前缀 + / + 归一化后的路径
  # 例如: TARGET_REGISTRY=registry.example.com -> registry.example.com/alpine 或 registry.example.com/oryd/hydra
  TARGET_REPO_FULL="${TARGET_REGISTRY}/${NORMALIZED_REPO}"
  USE_TAG="${TARGET_TAG:-$SOURCE_TAG}"
  # 为 ARM64 镜像添加 -arm64 后缀以区分
  TARGET_IMAGE="${TARGET_REPO_FULL}:${USE_TAG}-arm64"

  echo ">>> 打 tag: $IMAGE_SOURCE -> $TARGET_IMAGE"
  docker tag "$IMAGE_SOURCE" "$TARGET_IMAGE"

  # 是否确认
  if [ "$PUSH_CONFIRM" = "true" ]; then
    echo -n "确认推送到 $TARGET_IMAGE ? (y/N): "
    read -r ans
    if [[ ! "$ans" =~ ^[Yy]$ ]]; then
      echo "已取消推送该镜像。"
      continue
    fi
  fi

  echo ">>> 推送镜像: $TARGET_IMAGE"
  docker push "$TARGET_IMAGE"
  echo "✅ 已推送: $TARGET_IMAGE"

done < "$IMAGE_SOURCES_FILE"

echo ""
echo "全部 ARM64 镜像处理完成。"
