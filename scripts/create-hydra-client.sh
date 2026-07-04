#!/bin/bash
# 创建 Hydra OAuth2 客户端脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
GRAY='\033[0;37m'
WHITE='\033[1;37m'
NC='\033[0m'

# 参数
CLIENT_NAME="${1:-My Application}"
REDIRECT_URI="${2:-http://localhost:3000/callback}"
SCOPE="${3:-openid profile email phone}"
HYDRA_ADMIN_URL="${4:-http://localhost:4445}"

echo -e "${CYAN}==================================${NC}"
echo -e "${CYAN}创建 Hydra OAuth2 客户端${NC}"
echo -e "${CYAN}==================================${NC}"

# 构建请求体
REQUEST_BODY=$(cat <<EOF
{
  "client_name": "$CLIENT_NAME",
  "grant_types": ["authorization_code", "refresh_token"],
  "response_types": ["code", "id_token"],
  "scope": "$SCOPE",
  "redirect_uris": ["$REDIRECT_URI"],
  "token_endpoint_auth_method": "client_secret_post"
}
EOF
)

echo -e "\n${YELLOW}请求参数:${NC}"
echo -e "${GRAY}$REQUEST_BODY${NC}"

# 发送请求
RESPONSE=$(curl -s -X POST "$HYDRA_ADMIN_URL/admin/clients" \
  -H "Content-Type: application/json" \
  -d "$REQUEST_BODY")

# 检查是否成功
if echo "$RESPONSE" | grep -q "client_id"; then
    echo -e "\n${GREEN}✅ 客户端创建成功！${NC}"
    
    CLIENT_ID=$(echo "$RESPONSE" | grep -o '"client_id":"[^"]*"' | cut -d'"' -f4)
    CLIENT_SECRET=$(echo "$RESPONSE" | grep -o '"client_secret":"[^"]*"' | cut -d'"' -f4)
    
    echo -e "\n${CYAN}客户端信息:${NC}"
    echo -e "${CYAN}==================================${NC}"
    echo -e "${WHITE}Client ID:     $CLIENT_ID${NC}"
    echo -e "${WHITE}Client Secret: $CLIENT_SECRET${NC}"
    echo -e "${WHITE}Client Name:   $CLIENT_NAME${NC}"
    echo -e "${WHITE}Redirect URIs: $REDIRECT_URI${NC}"
    echo -e "${WHITE}Grant Types:   authorization_code, refresh_token${NC}"
    echo -e "${WHITE}Scope:         $SCOPE${NC}"
    echo -e "${CYAN}==================================${NC}"
    
    echo -e "\n${YELLOW}⚠️  请妥善保存 Client Secret，它只会显示一次！${NC}"
    
    echo -e "\n${CYAN}测试授权流程:${NC}"
    AUTH_URL=$(echo "$HYDRA_ADMIN_URL" | sed 's/4445/4444/')
    TEST_URL="${AUTH_URL}/oauth2/auth?client_id=$CLIENT_ID&response_type=code&scope=openid+profile+email&redirect_uri=$REDIRECT_URI&state=test"
    echo -e "${GRAY}$TEST_URL${NC}"
    
    # 保存到文件
    OUTPUT_FILE="hydra-client-$CLIENT_ID.json"
    echo "$RESPONSE" | jq ". + {created_at: \"$(date '+%Y-%m-%d %H:%M:%S')\"}" > "$OUTPUT_FILE" 2>/dev/null || echo "$RESPONSE" > "$OUTPUT_FILE"
    echo -e "\n${GREEN}✅ 客户端信息已保存到: $OUTPUT_FILE${NC}"
    
else
    echo -e "\n${RED}❌ 创建失败！${NC}"
    echo -e "${RED}错误信息:${NC}"
    echo -e "${GRAY}$RESPONSE${NC}"
    exit 1
fi
