#!/usr/bin/env bash
set -euo pipefail

# 使用 cmd/keycloak-migrate CLI 将 Keycloak 导出的用户迁移到 Kratos
# 依赖环境变量：
#   INPUT         Keycloak 导出 JSON 路径，默认 keycloak-users.json
#   KRATOS_ADMIN  Kratos Admin URL，例如 http://localhost:4434 或 https://one-auth.inside.agentour.cloud/kratos
#   DRY_RUN       是否 dry-run，默认 true（只打印，不创建）

INPUT="${INPUT:-keycloak-users.json}"
KRATOS_ADMIN="${KRATOS_ADMIN:-http://localhost:4434}"
DRY_RUN="${DRY_RUN:-true}"

echo "🔧 Keycloak → Kratos 迁移开始"
echo "   输入文件:   ${INPUT}"
echo "   KratosAdmin: ${KRATOS_ADMIN}"
echo "   DryRun:      ${DRY_RUN}"

if [ ! -f "${INPUT}" ]; then
  echo "❌ 找不到输入文件: ${INPUT}"
  exit 1
fi

# 在 one-auth 项目根目录下运行本脚本
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

cd "${ROOT_DIR}"

go run ./cmd/keycloak-migrate \
  -input "${INPUT}" \
  -kratos-admin "${KRATOS_ADMIN}" \
  -dry-run="${DRY_RUN}"

echo "✅ 迁移脚本执行完成"
