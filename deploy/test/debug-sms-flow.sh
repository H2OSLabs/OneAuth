#!/bin/bash
# SMS验证码流程实时诊断脚本

echo "========================================"
echo "SMS验证码流程实时诊断"
echo "========================================"
echo ""

# 检查容器状态
echo "1. 检查容器状态"
echo "----------------------------------------"
docker ps --filter name=oneauth-test --format "{{.Names}}\t{{.Status}}"
docker ps --filter name=kratos --format "{{.Names}}\t{{.Status}}"
echo ""

# 检查OneAuth环境变量
echo "2. 检查OneAuth环境变量"
echo "----------------------------------------"
docker exec oneauth-test env | grep -E "KRATOS_COURIER_API_KEY|SMS_PROVIDER|SMS_SIGN_NAME" | head -3
echo ""

# 检查网络连通性
echo "3. 检查网络连通性"
echo "----------------------------------------"
echo -n "Kratos -> OneAuth /health: "
docker exec oneauth-test-kratos wget -q -O- --timeout=2 http://oneauth-test:8080/health && echo "✅ OK" || echo "❌ FAILED"
echo ""

# 手动测试courier端点
echo "4. 手动测试courier端点"
echo "----------------------------------------"
RESULT=$(docker exec oneauth-test-kratos sh -c 'wget -q -O- --timeout=5 \
  --post-data="{\"to\":\"+8613800138000\",\"template_type\":\"login_code\",\"code\":\"999999\"}" \
  --header="Content-Type: application/json" \
  --header="X-API-Key: internal-kratos-courier-key-please-change" \
  http://oneauth-test:8080/api/kratos/courier' 2>&1)
echo "Response: $RESULT"
echo ""

# 检查Kratos courier配置
echo "5. 检查Kratos courier配置"
echo "----------------------------------------"
docker exec oneauth-test-kratos cat /etc/config/kratos/kratos.yml | grep -A 10 "channels:" | head -11
echo ""

# 实时监控OneAuth日志
echo "6. 实时监控OneAuth日志"
echo "----------------------------------------"
echo "准备监控OneAuth日志，请在前端发送验证码..."
echo "按 Ctrl+C 停止监控"
echo ""
sleep 2

# 启动日志监控（在后台）
docker logs -f --tail 0 oneauth-test 2>&1 | grep --line-buffered -E "Kratos courier|SMS sent|Invalid API key" &
LOG_PID=$!

# 等待用户按Ctrl+C
trap "kill $LOG_PID 2>/dev/null; echo ''; echo '监控已停止'; exit 0" INT

echo "监控中... (按Ctrl+C停止)"
wait $LOG_PID
