#!/bin/bash
# 跨域登出测试脚本

ONEAUTH_URL="http://localhost:8080"

echo "========================================="
echo "OneAuth 跨域登出功能测试"
echo "========================================="
echo ""

# 测试1: 使用 session_token 登出 (跨域场景)
echo "测试1: 跨域场景 - 使用 session_token"
echo "-----------------------------------"
curl -X POST "${ONEAUTH_URL}/api/oauth/logout" \
  -H "Content-Type: application/json" \
  -H "Origin: https://external-app.com" \
  -d '{
    "access_token": "ory_at_test_token",
    "refresh_token": "ory_rt_test_token",
    "session_token": "test_session_token"
  }' \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq .

echo ""
echo ""

# 测试2: 使用 Cookie 登出 (同域场景)
echo "测试2: 同域场景 - 使用 Cookie"
echo "-----------------------------------"
curl -X POST "${ONEAUTH_URL}/api/oauth/logout" \
  -H "Content-Type: application/json" \
  -H "Origin: http://localhost:8080" \
  -H "Cookie: ory_kratos_session=test_cookie_session" \
  -d '{
    "access_token": "ory_at_test_token",
    "refresh_token": "ory_rt_test_token"
  }' \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq .

echo ""
echo ""

# 测试3: 不提供任何 session 信息
echo "测试3: 无Session场景 - 只撤销tokens"
echo "-----------------------------------"
curl -X POST "${ONEAUTH_URL}/api/oauth/logout" \
  -H "Content-Type: application/json" \
  -d '{
    "access_token": "ory_at_test_token",
    "refresh_token": "ory_rt_test_token"
  }' \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq .

echo ""
echo ""

# 测试4: session_token 优先级测试
echo "测试4: 优先级测试 - session_token 优先于 Cookie"
echo "-----------------------------------"
curl -X POST "${ONEAUTH_URL}/api/oauth/logout" \
  -H "Content-Type: application/json" \
  -H "Cookie: ory_kratos_session=cookie_session" \
  -d '{
    "access_token": "ory_at_test_token",
    "refresh_token": "ory_rt_test_token",
    "session_token": "body_session_token"
  }' \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq .

echo ""
echo "========================================="
echo "测试完成"
echo "========================================="
echo ""
echo "请检查 OneAuth 日志,确认:"
echo "  - 测试1: 显示 '🔑 Using session_token from request body'"
echo "  - 测试2: 显示 '🍪 Using session from cookie'"
echo "  - 测试3: 显示 'ℹ️  No session token provided'"
echo "  - 测试4: 显示 '🔑 Using session_token from request body'"
