#!/usr/bin/env bash
set -euo pipefail

# 导出指定 Realm 的 Keycloak 用户到 JSON 文件
# 可以通过两种方式获取 Admin Token：
#   1) 直接提供 KEYCLOAK_ADMIN_TOKEN 环境变量
#   2) 提供 ADMIN_CLIENT_ID / ADMIN_CLIENT_SECRET 以及 ADMIN_REALM，脚本自动换取 token
#
# 依赖环境变量：
#   REALM                 要导出的业务 Realm 名称（用户所在 realm）
#   KEYCLOAK_BASE         Keycloak 基础 URL，例如 https://keycloak.example.com
#   OUTPUT                输出文件名（可选，默认 keycloak-${REALM}-users.json）
#   --- 方式一: 直接提供 token ---
#   KEYCLOAK_ADMIN_TOKEN  已获取的 Bearer Token
#   --- 方式二: 使用 admin client 自动获取 token ---
#   ADMIN_CLIENT_ID       管理 client 的 client_id（例如 synnovator-migration）
#   ADMIN_CLIENT_SECRET   对应的 client_secret
#   ADMIN_REALM           该 client 所在的 realm（常见为 master）

#REALM="${REALM:-agentour-test}"
REALM="${REALM:-agentour}"
KEYCLOAK_BASE="${KEYCLOAK_BASE:-https://auth.h2os.cloud}"
OUTPUT="${OUTPUT:-keycloak-${REALM}-users.json}"
KEYCLOAK_ADMIN_TOKEN="${KEYCLOAK_ADMIN_TOKEN:-}"
ADMIN_CLIENT_ID="${ADMIN_CLIENT_ID:-syntrust-admin}"
ADMIN_CLIENT_SECRET="${ADMIN_CLIENT_SECRET:-}"

ADMIN_REALM=${REALM}
if [ -z "${REALM}" ]; then
  echo "❌ REALM 未设置"
  exit 1
fi

if [ -z "${KEYCLOAK_BASE}" ]; then
  echo "❌ KEYCLOAK_BASE 未设置，例如 https://keycloak.example.com"
  exit 1
fi

if [ -z "${KEYCLOAK_ADMIN_TOKEN:-}" ] && [ -z "${ADMIN_CLIENT_SECRET:-}" ]; then
  echo "❌ ADMIN_CLIENT_SECRET 未设置"
  echo "   请导出 ADMIN_CLIENT_SECRET，或直接提供 KEYCLOAK_ADMIN_TOKEN"
  exit 1
fi

if [ -z "${KEYCLOAK_ADMIN_TOKEN:-}" ]; then
  # 尝试通过 admin client 换取 token
  if [ -n "${ADMIN_CLIENT_ID:-}" ] && [ -n "${ADMIN_CLIENT_SECRET:-}" ] && [ -n "${ADMIN_REALM:-}" ]; then
    echo "🔑 未提供 KEYCLOAK_ADMIN_TOKEN，尝试使用 ADMIN_CLIENT_ID/SECRET 获取 token..."

    TOKEN_RESPONSE=$(curl -sS \
      -d "grant_type=client_credentials" \
      -d "client_id=${ADMIN_CLIENT_ID}" \
      -d "client_secret=${ADMIN_CLIENT_SECRET}" \
      "${KEYCLOAK_BASE}/realms/${ADMIN_REALM}/protocol/openid-connect/token")

    # 从 JSON 响应中粗暴解析 access_token，避免依赖 jq
    KEYCLOAK_ADMIN_TOKEN=$(printf '%s
' "${TOKEN_RESPONSE}" | sed -n 's/.*"access_token"\s*:\s*"\([^"]*\)".*/\1/p')

    if [ -z "${KEYCLOAK_ADMIN_TOKEN}" ]; then
      echo "❌ 无法通过 ADMIN_CLIENT_ID/SECRET 获取 token"
      echo "   响应: ${TOKEN_RESPONSE}"
      exit 1
    fi

    echo "✅ 已通过 admin client 获取 token"
  else
    echo "❌ KEYCLOAK_ADMIN_TOKEN 未设置，且未提供 ADMIN_CLIENT_ID / ADMIN_CLIENT_SECRET / ADMIN_REALM"
    echo "   请至少按以下两种方式之一提供认证信息："
    echo "   1) 直接导出 KEYCLOAK_ADMIN_TOKEN 环境变量"
    echo "   2) 设置 ADMIN_CLIENT_ID / ADMIN_CLIENT_SECRET / ADMIN_REALM 以使用 client_credentials 获取 token"
    exit 1
  fi
fi

echo "🔍 导出 realm=${REALM} 用户到 ${OUTPUT}"

curl -sS \
  -H "Authorization: Bearer ${KEYCLOAK_ADMIN_TOKEN}" \
  -H "Content-Type: application/json" \
  "${KEYCLOAK_BASE}/admin/realms/${REALM}/users?max=50000" \
  > "${OUTPUT}"

echo "✅ 导出完成: ${OUTPUT}"
