# APIManager

统一管理多个 AI 供应商 API 的代理中转站，支持 Anthropic ↔ OpenAI 格式自动翻译。

## 功能

- **多供应商代理** — Bearer token / URL 路径 / 模型名前缀自动路由
- **格式翻译** — Anthropic Messages ↔ OpenAI Chat Completions 互译（含流式 SSE）
- **图片代理** — `/v1/images/generations` 和 `/v1/images/edits`
- **供应商管理** — Web 面板 CRUD，支持一键测试连通性和拉取模型列表
- **用量追踪** — 按供应商/模型/时间维度统计 Token 消耗
- **多用户隔离** — 每人独立管理自己的供应商和用量
- **熔断保护** — 连续失败自动熔断，避免拖垮 4GB 服务器

## 快速开始

```bash
# 本地构建
./deploy.sh local

# 或者手动：
cd server && go build -o tokenmanager . && ./tokenmanager
cd frontend && npm run dev
```

## 部署

```bash
# 全量部署到远程 jdy2
./deploy.sh

# 分别部署
./deploy.sh backend   # 仅后端
./deploy.sh frontend  # 仅前端
./deploy.sh nginx     # 仅 nginx 配置（自动检测 nginx 是否安装）
./deploy.sh local     # 本地构建（不推送远程）
```

首次部署需要设置环境变量：
```bash
export JWT_SECRET=<随机密钥>
export ADMIN_PASSWORD=<管理员密码>
export REGISTER_CODE=<注册邀请码>
```

## 供应商路由

Agent 发请求时带上 API key，代理自动匹配供应商：

```
Authorization: Bearer <供应商的 api_token>
```

匹配优先级：
1. **Token 匹配** — Bearer token 精确匹配 `providers.api_token`
2. **URL 路径** — `/:供应商名/v1/messages`
3. **模型前缀** — `model: "供应商名/模型名"`（自动去除前缀）
4. **模型列表匹配** — 遍历所有启用供应商的模型列表精确匹配
5. **默认供应商** — 以上都不匹配时取第一个启用的供应商

## API 端点

### 代理（公开）

| 端点 | 说明 |
|---|---|
| `POST /v1/messages` | Anthropic Messages |
| `POST /v1/chat/completions` | OpenAI Chat |
| `POST /v1/images/generations` | 图片生成 |
| `POST /v1/images/edits` | 图片编辑 |
| `GET /v1/models` | 模型列表 |
| `GET /health` | 健康检查 |

### 管理（JWT 认证）

| 端点 | 说明 |
|---|---|
| `POST /api/auth/login` | 登录 |
| `POST /api/auth/register` | 注册（需邀请码）|
| `GET/POST/PUT/DELETE /api/providers` | 供应商 CRUD |
| `POST /api/providers/fetch-models` | 拉取上游模型列表 |
| `POST /api/providers/:id/test` | 测试连通性 |
| `GET /api/usage` | 用量列表（分页）|
| `GET /api/usage/stats` | 用量统计 |
| `GET /api/usage/daily` | 每日趋势 |

## 环境变量

| 变量 | 必需 | 说明 |
|---|---|---|
| `JWT_SECRET` | 是 | JWT 签名密钥，无默认值 |
| `ADMIN_PASSWORD` | 是 | 管理员密码，无默认值 |
| `REGISTER_CODE` | 是 | 注册邀请码，无默认值 |
| `PORT` | 否 | 监听端口，默认 `8080` |
| `DB_PATH` | 否 | SQLite 文件路径，默认 `./data/tokenmanager.db` |
| `ADMIN_EMAIL` | 否 | 管理员用户名，默认 `admin` |

## 技术栈

| 层 | 技术 |
|---|---|
| 后端 | Go + Gin |
| 数据库 | SQLite（WAL 模式, pure Go, 无需 CGO） |
| 前端 | React 18 + TypeScript + Vite + Tailwind CSS |
| 部署 | systemd + nginx（反向代理 + SSL） |
