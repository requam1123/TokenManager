# APIManager

统一管理多个 AI 供应商 API 的代理中转站，部署在 `api.quam1123.top`。

## 功能

- 代理不同接口
- 自动格式翻译（Anthropic ↔ OpenAI），包括流式 SSE
- 支持图片生成 `/v1/images/generations` 和编辑 `/v1/images/edits`
- 供应商管理（CRUD）
- 用量记录（按供应商/模型筛选）
- 多用户隔离

## 供应商路由

Agent 发请求时带上 API key，代理自动匹配供应商：

```
Authorization: Bearer <供应商的 api_token>
```

三种路由方式（按优先级）：
1. **Token 匹配** — Bearer token 精确匹配 `providers.api_token`
2. **URL 路径** — `/:供应商名/v1/messages`
3. **模型前缀** — `model: "供应商名/模型名"`

## 目录结构

```
server/         # Go 后端（Gin + SQLite）
  handlers/     # HTTP handler
  proxy/        # HTTP 转发 + 熔断器
  transform/    # Anthropic ↔ OpenAI 格式翻译
  database/     # SQLite 初始化 + 迁移
  models/       # 数据结构
  middleware/   # JWT 认证
frontend/       # React 管理面板
nginx/          # Nginx 站点配置
deploy.sh       # 部署脚本
```

## 技术栈

| 层 | 技术 |
|---|---|
| 后端 | Go + Gin |
| 数据库 | SQLite（WAL 模式, pure Go） |
| 前端 | React + TypeScript + Vite + Tailwind CSS |
| 部署 | systemd + nginx + Let's Encrypt |

## 快速开始

```bash
# 后端
cd server
CGO_ENABLED=0 go build -ldflags="-s -w" -o tokenmanager-linux .
./tokenmanager-linux

# 前端
cd frontend
npm run dev
```

## 部署

```bash
# 后端构建并上传
cd server
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o tokenmanager-linux .
scp tokenmanager-linux jdy2:/home/quam1123/tokenmanager/
ssh jdy2 "sudo systemctl restart tokenmanager"

# 前端
cd frontend && npm run build
scp -r dist jdy2:/home/quam1123/tokenmanager/frontend/
```

## 环境变量

```
JWT_SECRET=     # JWT 签名密钥
ADMIN_EMAIL=    # 管理员账号
ADMIN_PASSWORD= # 管理员密码
PORT=8080       # 监听端口
DB_PATH=./data/tokenmanager.db
```

## API 端点

### 代理（公开）

| 端点 | 说明 |
|---|---|
| `POST /v1/messages` | Anthropic Messages |
| `POST /v1/chat/completions` | OpenAI Chat |
| `POST /v1/images/generations` | 图片生成 |
| `POST /v1/images/edits` | 图片编辑 |
| `GET /health` | 健康检查 |

### 管理（JWT 认证）

| 端点 | 说明 |
|---|---|
| `POST /api/auth/login` | 登录 |
| `POST /api/auth/register` | 注册 |
| `GET/POST/PUT/DELETE /api/providers` | 供应商 CRUD |
| `GET /api/usage` | 用量列表 |
| `GET /api/usage/stats` | 用量统计 |
| `GET /api/usage/daily` | 每日趋势 |
