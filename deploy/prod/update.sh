#!/bin/bash
set -euo pipefail

# ============================================
# OneAuth Production Update Script
# ============================================
#
# 角色:
#   - 本机(运行脚本)    : 协调器,SSH 出去
#   - Build host         : SSH 进去 git pull + docker buildx build --push
#   - Deploy host (prod) : SSH 进去 scp + docker compose pull/up
#   - Registry           : 镜像中转站 (registry.synnovator.com)
#
# Usage:
#   bash update.sh [TAG] [OPTIONS]
#
# Options:
#   --build-host  USER@IP   构建主机                (默认: root@218.91.114.178)
#   --deploy-host USER@IP   部署主机 (prod)         (默认: huangjiajia@47.116.160.70)
#   --build-only            只在 build host 上 build+push,不部署
#   --skip-build            跳过 build,直接在 prod 拉镜像重启
#   --dry-run               预览模式: 打印将执行的远程命令,不实际执行
#   --rollback              回滚到上次部署的镜像 digest
#   --yes                   非交互: 跳过部署前的二次确认 prompt
#
# Examples:
#   bash update.sh latest                          # 默认 build host + deploy host,一键发版
#   bash update.sh latest --build-only             # 只 build+push,不部署
#   bash update.sh latest --skip-build             # prod 直接拉最新 latest 重启
#   bash update.sh latest --dry-run                # 看一下脚本会做什么,不动手
#   bash update.sh --rollback                      # 回滚到上次镜像

# ---- Configuration ----
REGISTRY="registry.synnovator.com"
IMAGE_NAME="one-auth"

BUILD_HOST_DEFAULT="root@218.91.114.178"
DEPLOY_HOST_DEFAULT="huangjiajia@47.116.160.70"

BUILD_WORK_DIR="/opt/build/work/one-auth"           # 构建机上 clone 路径
DEPLOY_ROOT="/app/one-auth"                          # 部署机上新目录
OLD_DEPLOY_ROOT="/deploy/one-auth-prod"               # 部署机上旧目录(迁移源)
STALE_DIR="/app/one-auth-local"                       # 待清理的旧空目录

COMPOSE_FILE="docker-compose.traefik.yml"
CONTAINER_NAME="oneauth-prod"                         # 主容器名 (compose 文件硬编码)
HEALTH_TIMEOUT=30
HEALTH_INTERVAL=3
LAST_IMAGE_FILE_REMOTE="${DEPLOY_ROOT}/.last-image"  # prod 上备份当前镜像 digest

# ---- Colors / logging ----
RED='\033[0;31m'; GREEN='\033[0;32m'; YELLOW='\033[1;33m'; CYAN='\033[0;36m'; NC='\033[0m'
log()  { echo -e "${GREEN}[✓]${NC} $1"; }
warn() { echo -e "${YELLOW}[!]${NC} $1"; }
err()  { echo -e "${RED}[✗]${NC} $1"; exit 1; }
info() { echo -e "${CYAN}[→]${NC} $1"; }
hdr()  { echo; echo -e "${CYAN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"; echo -e "${CYAN}  $1${NC}"; echo -e "${CYAN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"; }

# ---- Parse options ----
IMAGE_TAG="latest"
BUILD_HOST="$BUILD_HOST_DEFAULT"
DEPLOY_HOST="$DEPLOY_HOST_DEFAULT"
DO_BUILD=true
DO_DEPLOY=true
DRY_RUN=false
DO_ROLLBACK=false
AUTO_YES=false

_EXPECT_BUILD_HOST=false
_EXPECT_DEPLOY_HOST=false
for arg in "$@"; do
    if [ "$_EXPECT_BUILD_HOST" = true ]; then BUILD_HOST="$arg"; _EXPECT_BUILD_HOST=false; continue; fi
    if [ "$_EXPECT_DEPLOY_HOST" = true ]; then DEPLOY_HOST="$arg"; _EXPECT_DEPLOY_HOST=false; continue; fi
    case "$arg" in
        --build-host)     _EXPECT_BUILD_HOST=true ;;
        --build-host=*)   BUILD_HOST="${arg#*=}" ;;
        --deploy-host)    _EXPECT_DEPLOY_HOST=true ;;
        --deploy-host=*)  DEPLOY_HOST="${arg#*=}" ;;
        --build-only)     DO_DEPLOY=false ;;
        --skip-build)     DO_BUILD=false ;;
        --dry-run)        DRY_RUN=true ;;
        --rollback)       DO_ROLLBACK=true; DO_BUILD=false ;;
        --yes|-y)         AUTO_YES=true ;;
        -*)               err "Unknown option: $arg" ;;
        *)                IMAGE_TAG="$arg" ;;
    esac
done

FULL_IMAGE="${REGISTRY}/${IMAGE_NAME}:${IMAGE_TAG}"

# ---- SSH wrappers (no-op in dry-run) ----
ssh_exec() {
    local host="$1"; shift
    local cmd="$*"
    if [ "$DRY_RUN" = true ]; then
        echo -e "${YELLOW}[dry-run] ssh ${host}${NC} <<'EOF'"
        echo "$cmd"
        echo "EOF"
        return 0
    fi
    ssh -o ConnectTimeout=10 -o StrictHostKeyChecking=accept-new "$host" "$cmd"
}

ssh_exec_quiet() {
    local host="$1"; shift
    if [ "$DRY_RUN" = true ]; then return 0; fi
    ssh -o ConnectTimeout=10 -o StrictHostKeyChecking=accept-new "$host" "$@"
}

scp_to() {
    local src="$1"; local host="$2"; local dst="$3"
    if [ "$DRY_RUN" = true ]; then
        echo -e "${YELLOW}[dry-run] scp ${src} ${host}:${dst}${NC}"
        return 0
    fi
    scp -q -o ConnectTimeout=10 -o StrictHostKeyChecking=accept-new "$src" "${host}:${dst}"
}

confirm() {
    [ "$AUTO_YES" = true ] && return 0
    [ "$DRY_RUN" = true ] && return 0
    read -r -p "$(echo -e ${YELLOW}'[?]'${NC}) $1 [y/N] " ans
    [[ "$ans" =~ ^[Yy]$ ]] || err "Aborted by user"
}

# ============================================
# Build phase (on BUILD_HOST)
# ============================================
do_build() {
    hdr "Build phase  →  ${BUILD_HOST}"
    local head_sha head_msg
    head_sha=$(git rev-parse --short HEAD)
    head_msg=$(git log -1 --pretty=%s)
    info "Source: ${head_sha} ${head_msg}"
    info "Work:   ${BUILD_HOST}:${BUILD_WORK_DIR}"
    info "Image:  ${FULL_IMAGE}"
    info "Method: git archive HEAD | ssh tar xf -  (no clone on build host)"

    confirm "同步本地 HEAD (${head_sha}) 到 ${BUILD_HOST}:${BUILD_WORK_DIR} 并 docker buildx build --push,继续?"

    # 1. Wipe + recreate build dir on remote
    ssh_exec "$BUILD_HOST" "
        set -euo pipefail
        rm -rf ${BUILD_WORK_DIR}
        mkdir -p ${BUILD_WORK_DIR}
        echo '[build] cleaned ${BUILD_WORK_DIR}'
    "

    # 2. Stream HEAD tarball to build host (git archive auto-excludes .git + gitignored)
    info "Streaming source via git archive..."
    if [ "$DRY_RUN" = true ]; then
        echo -e "${YELLOW}[dry-run]${NC} git archive --format=tar HEAD | ssh ${BUILD_HOST} 'cd ${BUILD_WORK_DIR} && tar xf -'"
    else
        git archive --format=tar HEAD | \
            ssh -o ConnectTimeout=10 -o StrictHostKeyChecking=accept-new "$BUILD_HOST" \
            "cd ${BUILD_WORK_DIR} && tar xf -"
    fi
    log "Source streamed to build host"

    # 3. Build + push
    ssh_exec "$BUILD_HOST" "
        set -euo pipefail
        cd ${BUILD_WORK_DIR}
        echo '[build] docker buildx build --push -t ${FULL_IMAGE}'
        docker buildx build --push -t '${FULL_IMAGE}' -f Dockerfile .
    "
    log "Image built & pushed: ${FULL_IMAGE}"
}

# ============================================
# Deploy phase (on DEPLOY_HOST)
# ============================================

# Detect first-run migration: /app/one-auth/docker-compose.traefik.yml doesn't exist yet.
# This is a READ-ONLY ssh test — always run for real (even in dry-run) so the
# preview reflects which branch will execute.
deploy_detect_first_run() {
    if ssh -o ConnectTimeout=10 -o StrictHostKeyChecking=accept-new \
            "$DEPLOY_HOST" "test -f ${DEPLOY_ROOT}/${COMPOSE_FILE}" 2>/dev/null; then
        echo "incremental"
    else
        echo "first-run"
    fi
}

deploy_first_run_migrate() {
    hdr "First-run migration  →  ${DEPLOY_HOST}"
    info "Old root: ${OLD_DEPLOY_ROOT}  (will be PRESERVED as rollback ref)"
    info "New root: ${DEPLOY_ROOT}"

    confirm "首次迁移: 从 ${OLD_DEPLOY_ROOT} 拷贝 .env+config 到 ${DEPLOY_ROOT},sed 改 registry,继续?"

    ssh_exec "$DEPLOY_HOST" "
        set -euo pipefail
        if [ ! -d '${OLD_DEPLOY_ROOT}' ]; then
            echo 'ERROR: ${OLD_DEPLOY_ROOT} not found — first-run migration impossible.'
            exit 1
        fi
        mkdir -p ${DEPLOY_ROOT}
        cp ${OLD_DEPLOY_ROOT}/.env ${DEPLOY_ROOT}/.env
        cp -r ${OLD_DEPLOY_ROOT}/config ${DEPLOY_ROOT}/config

        # sed registry, with timestamped backup
        ts=\$(date +%Y%m%d-%H%M%S)
        cp ${DEPLOY_ROOT}/.env ${DEPLOY_ROOT}/.env.bak.\${ts}
        sed -i 's|registry\.h2os\.cloud|registry.synnovator.com|g' ${DEPLOY_ROOT}/.env
        echo '[deploy] .env registry-rewritten (backup: .env.bak.'\${ts}')'
        grep -n 'registry\.' ${DEPLOY_ROOT}/.env || true
    "
    log ".env + config/ copied & sed'd"
}

# Always: scp the latest compose file (registry switched + future changes)
deploy_sync_compose() {
    info "Syncing ${COMPOSE_FILE} to ${DEPLOY_HOST}:${DEPLOY_ROOT}/"
    local script_dir
    script_dir="$(cd "$(dirname "$0")" && pwd)"

    # Pre-flight: file must exist locally
    [ -f "${script_dir}/${COMPOSE_FILE}" ] || err "Local ${script_dir}/${COMPOSE_FILE} missing"

    # Backup remote then overwrite
    ssh_exec_quiet "$DEPLOY_HOST" "
        set -euo pipefail
        if [ -f '${DEPLOY_ROOT}/${COMPOSE_FILE}' ]; then
            ts=\$(date +%Y%m%d-%H%M%S)
            cp '${DEPLOY_ROOT}/${COMPOSE_FILE}' '${DEPLOY_ROOT}/${COMPOSE_FILE}.bak.'\${ts}
        fi
    "
    scp_to "${script_dir}/${COMPOSE_FILE}" "$DEPLOY_HOST" "${DEPLOY_ROOT}/${COMPOSE_FILE}"
    log "compose synced"
}

deploy_backup_image_digest() {
    info "Backing up current oneauth image digest..."
    ssh_exec_quiet "$DEPLOY_HOST" "
        digest=\$(docker inspect ${CONTAINER_NAME} --format '{{.Image}}' 2>/dev/null || echo '')
        if [ -n \"\$digest\" ]; then
            echo \"\$digest\" > ${LAST_IMAGE_FILE_REMOTE}
            echo '[deploy] backup digest:' \"\${digest:0:32}\"...
        else
            echo '[deploy] no running container (skipped backup)'
        fi
    "
}

deploy_pull_and_up() {
    info "Pulling oneauth image + recreate"
    ssh_exec "$DEPLOY_HOST" "
        set -euo pipefail
        cd ${DEPLOY_ROOT}
        echo '[deploy] docker compose pull oneauth'
        docker compose -f ${COMPOSE_FILE} pull oneauth
        echo '[deploy] docker compose up -d oneauth (rolling recreate)'
        docker compose -f ${COMPOSE_FILE} up -d oneauth
    "
    log "Pulled & recreated"
}

deploy_health_check() {
    info "Health check ${CONTAINER_NAME} (timeout ${HEALTH_TIMEOUT}s, ${HEALTH_INTERVAL}s interval)"
    if [ "$DRY_RUN" = true ]; then
        info "[dry-run] skipping health check"
        return 0
    fi
    local elapsed=0
    while [ $elapsed -lt $HEALTH_TIMEOUT ]; do
        if ssh_exec_quiet "$DEPLOY_HOST" "docker exec ${CONTAINER_NAME} wget -qO- http://localhost:8080/health 2>/dev/null | grep -iq ok"; then
            log "Health OK"
            return 0
        fi
        sleep $HEALTH_INTERVAL
        elapsed=$((elapsed + HEALTH_INTERVAL))
        echo -n "."
    done
    echo
    return 1
}

deploy_cleanup_stale() {
    info "Cleaning stale empty dir ${STALE_DIR}"
    ssh_exec_quiet "$DEPLOY_HOST" "
        if [ -d '${STALE_DIR}' ]; then
            rmdir '${STALE_DIR}' 2>/dev/null && echo '[deploy] rmdir'd ${STALE_DIR}' || echo '[deploy] ${STALE_DIR} not empty, skipped'
        else
            echo '[deploy] ${STALE_DIR} already gone'
        fi
    " || true
}

do_rollback() {
    hdr "Rollback  →  ${DEPLOY_HOST}"
    confirm "回滚 ${CONTAINER_NAME} 到 ${LAST_IMAGE_FILE_REMOTE} 记录的镜像,继续?"
    ssh_exec "$DEPLOY_HOST" "
        set -euo pipefail
        if [ ! -f '${LAST_IMAGE_FILE_REMOTE}' ]; then
            echo 'ERROR: ${LAST_IMAGE_FILE_REMOTE} not found — no rollback target.'
            exit 1
        fi
        prev=\$(cat '${LAST_IMAGE_FILE_REMOTE}')
        cd ${DEPLOY_ROOT}
        echo '[rollback] re-tagging '\"\${prev:0:32}\"'... as ${FULL_IMAGE}'
        docker tag \"\$prev\" '${FULL_IMAGE}'
        docker compose -f ${COMPOSE_FILE} up -d oneauth
    "
    deploy_health_check || warn "Rollback health check failed — check docker logs ${CONTAINER_NAME}"
    log "Rollback complete"
}

# ============================================
# Main
# ============================================
hdr "OneAuth Update"
echo "  Tag:         ${IMAGE_TAG}"
echo "  Image:       ${FULL_IMAGE}"
echo "  Build host:  ${BUILD_HOST}"
echo "  Deploy host: ${DEPLOY_HOST}"
echo "  Build:       ${DO_BUILD}      Deploy: ${DO_DEPLOY}      Dry-run: ${DRY_RUN}"
echo

if [ "$DO_ROLLBACK" = true ]; then
    do_rollback
    exit 0
fi

if [ "$DO_BUILD" = true ]; then
    do_build
fi

if [ "$DO_DEPLOY" = true ]; then
    mode=$(deploy_detect_first_run)
    info "Deploy mode: ${mode}"

    if [ "$mode" = "first-run" ]; then
        deploy_first_run_migrate
    fi

    deploy_sync_compose
    deploy_backup_image_digest

    confirm "准备执行 docker compose pull + up -d oneauth,继续?"
    deploy_pull_and_up

    if deploy_health_check; then
        deploy_cleanup_stale
        hdr "Done"
        echo "  URL:    https://one-auth.h2os.cloud"
        echo "  Logs:   ssh ${DEPLOY_HOST} docker logs -f ${CONTAINER_NAME}"
        echo "  Rollback: bash $0 --rollback --deploy-host ${DEPLOY_HOST}"
        echo
    else
        warn "Health check failed after ${HEALTH_TIMEOUT}s"
        if [ "$AUTO_YES" = false ]; then
            read -r -p "$(echo -e ${YELLOW}'[?]'${NC}) Auto rollback? [y/N] " ans
            [[ "$ans" =~ ^[Yy]$ ]] && do_rollback || err "Manual fix needed: ssh ${DEPLOY_HOST} docker logs ${CONTAINER_NAME}"
        else
            do_rollback
        fi
    fi
fi
