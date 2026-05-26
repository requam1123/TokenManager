#!/bin/bash
# TokenManager 一键部署脚本
# 用法:
#   ./deploy.sh          — 全量部署到远程（后端 + 前端）
#   ./deploy.sh backend  — 仅部署后端到远程
#   ./deploy.sh frontend — 仅部署前端到远程
#   ./deploy.sh nginx    — 仅更新远程 nginx 配置（需远程已安装 nginx）
#   ./deploy.sh local    — 本地构建（编译后端 + 构建前端，不推送）
set -e

# ── 配置 ──────────────────────────────────────────
CONFIG_FILE="$(cd "$(dirname "$0")" && pwd)/deploy.conf"
if [ -f "$CONFIG_FILE" ]; then
    source "$CONFIG_FILE"
else
    REMOTE="jdy2"
    REMOTE_DIR="/home/quam1123/tokenmanager"
    SERVICE="tokenmanager"
    HEALTH_URL="https://api.quam1123.top"
fi
PROJECT_DIR="$(cd "$(dirname "$0")" && pwd)"

# sudo 密码从环境变量读取，不硬编码
if [ -z "$SUDO_PASS" ]; then
    echo -n "请输入远程服务器 sudo 密码: "
    read -s SUDO_PASS
    echo ""
fi

# ── 颜色 ──────────────────────────────────────────
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

info()  { echo -e "${GREEN}[✓]${NC} $1"; }
warn()  { echo -e "${YELLOW}[!]${NC} $1"; }
fail()  { echo -e "${RED}[✗]${NC} $1"; exit 1; }

# ── 后端部署 ──────────────────────────────────────
deploy_backend() {
    echo ""
    echo "══════════════════════════════════════"
    echo "  后端部署"
    echo "══════════════════════════════════════"

    # 编译
    cd "$PROJECT_DIR/server"
    info "编译 Linux/amd64 二进制..."
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o tokenmanager-linux .
    SIZE=$(ls -lh tokenmanager-linux | awk '{print $5}')
    info "编译完成: $SIZE"

    # 上传（先传 .new 再 mv，避免传输中断导致服务不可用）
    info "上传二进制到 $REMOTE..."
    scp tokenmanager-linux "$REMOTE:$REMOTE_DIR/tokenmanager-linux.new"

    # 替换并重启
    info "替换二进制并重启服务..."
    ssh "$REMOTE" "
        cd $REMOTE_DIR
        mv tokenmanager-linux.new tokenmanager-linux
        chmod +x tokenmanager-linux
        echo '$SUDO_PASS' | sudo -S systemctl restart $SERVICE 2>/dev/null
        sleep 2
    "

    # 验证
    STATUS=$(ssh "$REMOTE" "echo '$SUDO_PASS' | sudo -S systemctl is-active $SERVICE 2>/dev/null" || true)
    if [ "$STATUS" = "active" ]; then
        info "服务状态: active (running)"
    else
        fail "服务启动失败！请检查: ssh $REMOTE 'journalctl -u $SERVICE -n 20'"
    fi
}

# ── 前端部署 ──────────────────────────────────────
deploy_frontend() {
    echo ""
    echo "══════════════════════════════════════"
    echo "  前端部署"
    echo "══════════════════════════════════════"

    cd "$PROJECT_DIR/frontend"

    # 构建
    info "构建前端生产包..."
    npm run build 2>&1 | tail -5

    # 上传
    info "上传 dist/ 到 $REMOTE..."
    scp -r dist "$REMOTE:$REMOTE_DIR/frontend/"
    info "前端部署完成"
}

# ── Nginx 部署 ────────────────────────────────────
deploy_nginx() {
    echo ""
    echo "══════════════════════════════════════"
    echo "  Nginx 配置更新"
    echo "══════════════════════════════════════"

    # 检测远程是否有 nginx，没有则跳过
    if ! ssh "$REMOTE" "command -v nginx &>/dev/null"; then
        warn "远程服务器未安装 nginx，跳过"
        return
    fi

    info "上传 nginx 配置..."
    scp "$PROJECT_DIR/nginx/tokenmanager.conf" "$REMOTE:$REMOTE_DIR/tokenmanager.conf.new"

    info "替换并重载 nginx..."
    ssh "$REMOTE" "
        echo '$SUDO_PASS' | sudo -S cp $REMOTE_DIR/tokenmanager.conf.new /etc/nginx/sites-enabled/tokenmanager.conf 2>/dev/null
        echo '$SUDO_PASS' | sudo -S nginx -t 2>&1 && echo '$SUDO_PASS' | sudo -S nginx -s reload 2>/dev/null
    "
    info "Nginx 重载完成"
}

# ── 本地构建 ──────────────────────────────────────
deploy_local() {
    echo ""
    echo "══════════════════════════════════════"
    echo "  本地构建"
    echo "══════════════════════════════════════"

    cd "$PROJECT_DIR/server"
    info "编译后端..."
    go build -ldflags="-s -w" -o tokenmanager .
    info "后端编译完成: $(ls -lh tokenmanager | awk '{print $5}')"

    cd "$PROJECT_DIR/frontend"
    info "构建前端..."
    npm run build 2>&1 | tail -3
    info "前端构建完成"

    info "本地构建完成"
}

# ── 健康检查 ──────────────────────────────────────
health_check() {
    echo ""
    echo "══════════════════════════════════════"
    echo "  健康检查"
    echo "══════════════════════════════════════"

    HEALTH=$(curl -s --max-time 5 "${HEALTH_URL}/health" 2>/dev/null || echo "FAIL")
    if echo "$HEALTH" | grep -q '"healthy"'; then
        info "API 健康检查: $HEALTH"
    else
        warn "API 健康检查失败: $HEALTH"
    fi

    HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" --max-time 5 "${HEALTH_URL}/" 2>/dev/null || echo "000")
    if [ "$HTTP_CODE" = "200" ]; then
        info "前端页面: HTTP $HTTP_CODE"
    else
        warn "前端页面: HTTP $HTTP_CODE"
    fi
}

# ── 主流程 ────────────────────────────────────────
MODE="${1:-all}"

case "$MODE" in
    backend|server|b)
        deploy_backend
        health_check
        ;;
    frontend|front|f)
        deploy_frontend
        health_check
        ;;
    nginx|n)
        deploy_nginx
        health_check
        ;;
    local|l)
        deploy_local
        ;;
    all|"")
        deploy_backend
        deploy_frontend
        deploy_nginx
        health_check
        ;;
    *)
        echo "用法: $0 [backend|frontend|nginx|all]"
        exit 1
        ;;
esac

echo ""
info "部署完成 ✅"
