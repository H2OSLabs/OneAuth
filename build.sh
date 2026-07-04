#!/bin/bash

# ===============================================
# OneAuth 容器化构建脚本
# 使用多阶段 Dockerfile 在容器中完成所有构建
# ===============================================

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 日志函数
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

log_debug() {
    echo -e "${BLUE}[DEBUG]${NC} $1"
}

# 打印帮助信息
print_help() {
    echo -e "${BLUE}OneAuth 容器化构建脚本${NC}"
    echo ""
    echo "用法: $0 [选项]"
    echo ""
    echo "选项:"
    echo "  -h, --help          显示此帮助信息"
    echo "  -t, --tag TAG       指定镜像标签 (可多次使用指定多个标签)"
    echo "                      格式: TAG 或 IMAGE:TAG"
    echo "  -p, --push          构建后推送到 registry"
    echo "  -r, --registry URL  指定 registry URL"
    echo "  --no-cache          禁用 Docker 缓存"
    echo "  --test              构建后运行测试"
    echo "  --clean             构建前清理旧镜像"
    echo ""
    echo "示例:"
    echo "  $0                           # 基本构建 (latest)"
    echo "  $0 --clean                   # 清理旧镜像后构建"
    echo "  $0 -t v1.0.0                 # 构建版本，单个标签"
    echo "  $0 -t latest -t v1.0.0       # 同时打 latest 和 v1.0.0 标签"
    echo "  $0 -t v1.0.0 -p -r registry.example.com  # 构建并推送到私有仓库"
}

# 默认值
IMAGE_NAME="oneauth/one-auth"
IMAGE_TAG="latest"
IMAGE_TAGS=()  # 支持多个标签
PUSH_IMAGE=false
REGISTRY=""
NO_CACHE=""
RUN_TEST=false
CLEAN_BUILD=false

# 解析命令行参数
while [[ $# -gt 0 ]]; do
    case $1 in
        -h|--help)
            print_help
            exit 0
            ;;
        -t|--tag)
            # 支持多次使用 -t 参数指定多个标签
            if [[ "$2" == *":"* ]]; then
                # 如果包含冒号，分离镜像名和标签
                IMAGE_NAME="${2%:*}"
                tag="${2#*:}"
            else
                # 否则只是标签
                tag="$2"
            fi

            # 添加到标签数组
            IMAGE_TAGS+=("$tag")

            # 第一个标签作为主标签
            if [[ -z "$IMAGE_TAG" || "$IMAGE_TAG" == "latest" ]]; then
                IMAGE_TAG="$tag"
            fi

            shift 2
            ;;
        -p|--push)
            PUSH_IMAGE=true
            shift
            ;;
        -r|--registry)
            REGISTRY="$2"
            shift 2
            ;;
        --no-cache)
            NO_CACHE="--no-cache"
            shift
            ;;
        --test)
            RUN_TEST=true
            shift
            ;;
        --clean)
            CLEAN_BUILD=true
            shift
            ;;
        *)
            echo -e "${RED}[ERROR] 未知参数: $1${NC}"
            print_help
            exit 1
            ;;
    esac
done

# 如果没有指定标签，使用默认值
if [[ ${#IMAGE_TAGS[@]} -eq 0 ]]; then
    IMAGE_TAGS=("latest")
fi

# 初始化额外标签数组
ADDITIONAL_TAGS=()

# 设置完整镜像名称
if [[ -n "$REGISTRY" ]]; then
    FULL_IMAGE_NAME="${REGISTRY}/${IMAGE_NAME}:${IMAGE_TAG}"
else
    FULL_IMAGE_NAME="${IMAGE_NAME}:${IMAGE_TAG}"
fi

# 检查Docker
check_docker() {
    if ! command -v docker &> /dev/null; then
        log_error "Docker 未安装或不在PATH中"
        exit 1
    fi

    if ! docker info &> /dev/null; then
        log_error "Docker 服务未运行"
        exit 1
    fi

    log_info "Docker 环境检查通过"
}

# 构建镜像
build_image() {
    log_info "开始构建镜像: $FULL_IMAGE_NAME"

    local build_args=""

    # 添加no-cache选项
    if [[ "$NO_CACHE" != "" ]]; then
        build_args="$build_args --no-cache"
    fi

    # 添加构建参数
    build_args="$build_args --build-arg BUILD_DATE=$(date -u +'%Y-%m-%dT%H:%M:%SZ' 2>/dev/null || date -u)"
    build_args="$build_args --build-arg VCS_REF=$(git rev-parse --short HEAD 2>/dev/null || echo 'unknown')"

    # 添加 --load 参数确保镜像加载到本地 Docker（如果需要推送镜像，必须先加载）
    build_args="$build_args --load"

    # 构建命令
    local build_cmd="docker build $build_args -f Dockerfile -t $FULL_IMAGE_NAME ."

    log_debug "执行命令: $build_cmd"

    if eval "$build_cmd"; then
        log_info "镜像构建成功: $FULL_IMAGE_NAME"

        # 验证镜像是否在本地 Docker 中
        if docker images "$FULL_IMAGE_NAME" --format "{{.Repository}}:{{.Tag}}" | grep -q "$FULL_IMAGE_NAME"; then
            log_info "✅ 镜像已成功加载到本地 Docker"
        else
            log_warn "⚠️  镜像可能未正确加载到本地"
        fi

        # 为其他指定的标签打标签
        create_additional_tags
    else
        log_error "镜像构建失败"
        exit 1
    fi
}

# 为指定的多个标签打标签
create_additional_tags() {
    # 如果指定了多个标签，为其他标签打标签
    if [[ ${#IMAGE_TAGS[@]} -gt 1 ]]; then
        log_info "为镜像创建额外的标签..."

        for tag in "${IMAGE_TAGS[@]}"; do
            # 跳过主标签（已经构建了）
            if [[ "$tag" == "$IMAGE_TAG" ]]; then
                continue
            fi

            # 构建标签名称
            if [[ -n "$REGISTRY" ]]; then
                tag_name="${REGISTRY}/${IMAGE_NAME}:${tag}"
            else
                tag_name="${IMAGE_NAME}:${tag}"
            fi

            log_info "创建标签: $tag_name"

            if docker tag "$FULL_IMAGE_NAME" "$tag_name"; then
                log_info "✅ 标签创建成功: $tag_name"
                # 将标签添加到推送列表
                ADDITIONAL_TAGS+=("$tag_name")
            else
                log_error "标签创建失败: $tag_name"
                exit 1
            fi
        done
    fi
}

# 测试镜像
test_image() {
    log_info "测试构建的镜像..."

    # 启动测试容器
    local container_name="oneauth-test-$$"

    log_info "启动测试容器: $container_name"

    docker run -d --name "$container_name" \
        -p 18080:8080 \
        -e KRATOS_PUBLIC_URL=http://localhost:4433 \
        -e HYDRA_PUBLIC_URL=http://localhost:4444 \
        "$FULL_IMAGE_NAME" >/dev/null

    # 等待启动
    sleep 5

    # 检查容器状态
    if docker ps | grep -q "$container_name"; then
        log_info "容器启动成功"

        # 尝试健康检查
        if docker exec "$container_name" wget -q -O- http://localhost:8080/health 2>/dev/null; then
            log_info "健康检查通过"
        else
            log_warn "健康检查失败（可能端点不存在）"
        fi

        # 停止测试容器
        docker stop "$container_name" >/dev/null 2>&1
        docker rm "$container_name" >/dev/null 2>&1

        log_info "测试完成，容器已清理"
    else
        log_error "容器启动失败"
        docker logs "$container_name" 2>/dev/null || true
        docker rm -f "$container_name" 2>/dev/null || true
        exit 1
    fi

    # 显示镜像信息
    local image_size=$(docker images "$FULL_IMAGE_NAME" --format "{{.Size}}")
    log_info "镜像大小: $image_size"
}

# 推送镜像
push_image() {
    if [[ "$PUSH_IMAGE" == "true" ]]; then
        if [[ -z "$REGISTRY" ]]; then
            log_warn "未指定registry，跳过推送"
            return
        fi

        log_info "推送镜像到registry: $REGISTRY"

        # 推送主镜像
        if docker push "$FULL_IMAGE_NAME"; then
            log_info "主镜像推送成功: $FULL_IMAGE_NAME"
        else
            log_error "主镜像推送失败"
            exit 1
        fi

        # 推送额外的标签
        for tag in "${ADDITIONAL_TAGS[@]}"; do
            log_info "推送额外标签: $tag"
            if docker push "$tag"; then
                log_info "额外标签推送成功: $tag"
            else
                log_error "额外标签推送失败: $tag"
                exit 1
            fi
        done

        if [[ ${#ADDITIONAL_TAGS[@]} -gt 0 ]]; then
            log_info "所有镜像标签推送完成"
        fi
    fi
}

# 清理资源
cleanup_resources() {
    if [[ "$CLEAN_BUILD" == true ]]; then
        log_info "清理中间镜像和容器..."

        # 清理悬空镜像
        docker image prune -f &>/dev/null || true

        log_info "清理完成"
    fi
}

# 显示构建摘要
show_summary() {
    log_info "构建摘要:"
    echo "  镜像名称: $FULL_IMAGE_NAME"
    echo "  Dockerfile: Dockerfile (多阶段构建)"

    # 显示所有标签
    echo "  镜像标签:"
    echo "    - $FULL_IMAGE_NAME (主标签)"
    if [[ ${#ADDITIONAL_TAGS[@]} -gt 0 ]]; then
        for tag in "${ADDITIONAL_TAGS[@]}"; do
            echo "    - $tag"
        done
    fi

    # 显示镜像详细信息
    echo ""
    echo "镜像信息:"
    docker images "$FULL_IMAGE_NAME" --format "table {{.Repository}}:{{.Tag}}\t{{.ID}}\t{{.Size}}\t{{.CreatedAt}}"

    # 显示额外标签的镜像信息
    if [[ ${#ADDITIONAL_TAGS[@]} -gt 0 ]]; then
        for tag in "${ADDITIONAL_TAGS[@]}"; do
            docker images "$tag" --format "{{.Repository}}:{{.Tag}}\t{{.ID}}\t{{.Size}}\t{{.CreatedAt}}"
        done
    fi

    echo ""
    log_info "镜像构建完成！"
    echo ""
    echo "运行命令:"
    echo "  docker run -d -p 8080:8080 -p 80:80 \\"
    echo "    -e KRATOS_PUBLIC_URL=http://kratos:4433 \\"
    echo "    -e HYDRA_PUBLIC_URL=http://hydra:4444 \\"
    echo "    $FULL_IMAGE_NAME"
    echo ""
    echo "或使用 docker-compose:"
    echo "  docker-compose up -d"
    echo ""
}

# 主函数
main() {
    log_info "OneAuth 容器化构建工具启动"

    # 清理旧镜像
    if [[ "$CLEAN_BUILD" == true ]]; then
        log_info "清理旧镜像..."
        docker image prune -f || true
        docker rmi "$IMAGE_NAME:$IMAGE_TAG" 2>/dev/null || true
    fi

    # 检查 Docker
    check_docker

    # 显示配置
    log_info "构建配置:"
    echo "  镜像名称: $FULL_IMAGE_NAME"
    echo "  推送镜像: ${PUSH_IMAGE}"
    echo "  使用缓存: $([ -z "$NO_CACHE" ] && echo "true" || echo "false")"
    echo ""

    # 构建流程
    build_image

    if [[ "$RUN_TEST" == true ]]; then
        test_image
    fi

    push_image
    cleanup_resources
    show_summary
}

# 错误处理
trap 'log_error "构建过程中发生错误，行号: $LINENO"' ERR

# 执行主函数
main "$@"
