#!/bin/bash
# OneAuth 登录问题诊断脚本

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

echo -e "${CYAN}=================================="
echo "OneAuth 登录问题诊断"
echo -e "==================================${NC}\n"

# 1. 检查 Hydra 客户端配置
echo -e "${YELLOW}[1/5] 检查 Hydra 客户端配置...${NC}"
CLIENT_INFO=$(docker compose exec -T hydra hydra get client synnovator-web --endpoint http://localhost:4445 2>&1)

if echo "$CLIENT_INFO" | grep -q "not found"; then
    echo -e "${RED}❌ synnovator-web 客户端不存在${NC}"
    echo -e "${YELLOW}需要运行: cd scripts && ./init-hydra-clients.sh${NC}"
    exit 1
else
    echo -e "${GREEN}✅ synnovator-web 客户端存在${NC}"

    # 提取 redirect_uris
    echo -e "${CYAN}Redirect URIs:${NC}"
    echo "$CLIENT_INFO" | grep -A 10 "redirect_uris" || echo "无法解析 redirect_uris"
fi

# 2. 检查最近的 Kratos 错误日志
echo -e "\n${YELLOW}[2/5] 检查 Kratos 错误日志...${NC}"
KRATOS_ERRORS=$(docker compose logs kratos --tail 50 | grep -i "error\|400\|fail" | tail -20)

if [ -n "$KRATOS_ERRORS" ]; then
    echo -e "${RED}发现 Kratos 错误:${NC}"
    echo "$KRATOS_ERRORS"
else
    echo -e "${GREEN}✅ 无明显错误${NC}"
fi

# 3. 检查 Hydra 登录流程日志
echo -e "\n${YELLOW}[3/5] 检查 Hydra 登录流程...${NC}"
HYDRA_LOGIN=$(docker compose logs hydra --tail 50 | grep -i "login\|consent\|redirect" | tail -20)

if [ -n "$HYDRA_LOGIN" ]; then
    echo -e "${CYAN}Hydra 登录流程:${NC}"
    echo "$HYDRA_LOGIN"
else
    echo -e "${YELLOW}⚠ 无登录流程日志${NC}"
fi

# 4. 检查 OneAuth 后端日志
echo -e "\n${YELLOW}[4/5] 检查 OneAuth 后端日志...${NC}"
ONEAUTH_LOGS=$(docker compose logs oneauth --tail 50 | grep -i "error\|login\|oauth" | tail -20)

if [ -n "$ONEAUTH_LOGS" ]; then
    echo -e "${CYAN}OneAuth 日志:${NC}"
    echo "$ONEAUTH_LOGS"
else
    echo -e "${YELLOW}⚠ 无相关日志${NC}"
fi

# 5. 测试 OAuth2 flow
echo -e "\n${YELLOW}[5/5] 测试 OAuth2 端点...${NC}"

# 获取域名
DOMAIN=$(grep "^ONEAUTH_WEB_URL=" .env 2>/dev/null | cut -d'=' -f2 | sed 's/https\?:\/\///')
if [ -z "$DOMAIN" ]; then
    DOMAIN="one-auth.agentour.cloud"
fi

echo -e "${CYAN}测试域名: ${DOMAIN}${NC}"

# 测试 OIDC discovery
echo -e "\n${CYAN}测试 OIDC Discovery:${NC}"
OIDC_RESPONSE=$(curl -s "https://${DOMAIN}/.well-known/openid-configuration" 2>&1)

if echo "$OIDC_RESPONSE" | grep -q "issuer"; then
    echo -e "${GREEN}✅ OIDC Discovery 正常${NC}"
    echo "$OIDC_RESPONSE" | jq -r '.authorization_endpoint, .token_endpoint' 2>/dev/null || echo "$OIDC_RESPONSE"
else
    echo -e "${RED}❌ OIDC Discovery 失败${NC}"
    echo "$OIDC_RESPONSE"
fi

# 总结
echo -e "\n${CYAN}=================================="
echo "诊断完成"
echo -e "==================================${NC}\n"

echo -e "${YELLOW}常见问题和解决方案:${NC}"
echo -e "
1. ${CYAN}如果 synnovator-web 客户端不存在:${NC}
   cd scripts && ./init-hydra-clients.sh

2. ${CYAN}如果 redirect_uri 不匹配:${NC}
   - 检查前端配置的 redirect_uri
   - 确保与 Hydra 客户端配置完全一致（包括协议、域名、端口、路径）

3. ${CYAN}如果 Kratos 返回 400 错误:${NC}
   - 检查请求参数是否正确
   - 查看详细错误信息: docker compose logs kratos -f

4. ${CYAN}如果 login_challenge 无效:${NC}
   - Hydra 可能重启过，导致 session 丢失
   - 让用户重新发起登录流程

5. ${CYAN}如果 CORS 错误:${NC}
   - 检查 Hydra 的 CORS 配置
   - 确保 serve.public.cors.allowed_origins 包含前端域名
"
