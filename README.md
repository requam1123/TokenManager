# APIManager

多供应商 AI API 代理中转站。Agent 用上游 API key 直连，代理自动匹配供应商并转发请求，支持 Anthropic ↔ OpenAI 格式互译。

## 快速开始

```bash
# 复制部署配置
cp deploy.conf.example deploy.conf

# 本地构建
./deploy.sh local

# 或手动启动
cd server && go build -o tokenmanager . && ./tokenmanager
```

## 使用方式

Agent 配置时将 API 地址指向代理，API Key 填供应商的 token：

```
ANTHROPIC_BASE_URL=https://api.quam1123.top
ANTHROPIC_API_KEY=<供应商的 api_token>
```

代理根据 `Authorization: Bearer` 精确匹配供应商，一个 token 对应一个供应商。支持 Anthropic 和 OpenAI 两种协议格式，代理自动翻译。

## 部署

```bash
./deploy.sh          # 全量部署到远程
./deploy.sh backend  # 仅后端
./deploy.sh frontend # 仅前端
./deploy.sh nginx    # 仅 nginx（自动检测远程是否安装）
./deploy.sh local    # 本地构建
```

部署配置在 `deploy.conf`，首次使用复制 `deploy.conf.example` 并修改。

### 环境变量

| 变量 | 必需 | 说明 |
|---|---|---|
| `JWT_SECRET` | 是 | JWT 签名密钥 |
| `ADMIN_PASSWORD` | 是 | 管理员密码 |
| `REGISTER_CODE` | 是 | 注册邀请码 |
| `PORT` | 否 | 监听端口，默认 `8080` |
| `DB_PATH` | 否 | SQLite 路径，默认 `./data/tokenmanager.db` |
| `ADMIN_EMAIL` | 否 | 管理员用户名，默认 `admin` |

## API

### 代理端点（带 Bearer token 即可用）

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/v1/messages` | Anthropic Messages |
| POST | `/v1/chat/completions` | OpenAI Chat |
| POST | `/v1/images/generations` | 图片生成 |
| POST | `/v1/images/edits` | 图片编辑 |
| POST | `/v1/responses` | OpenAI Responses |
| GET | `/v1/models` | 上游模型列表 |
| GET | `/health` | 健康检查 |

### 管理端点（需 JWT 登录）

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/auth/login` | 登录 |
| POST | `/api/auth/register` | 注册 |
| GET/POST/PUT/DELETE | `/api/providers[/:id]` | 供应商管理 |
| POST | `/api/providers/fetch-models` | 拉取上游模型 |
| POST | `/api/providers/:id/test` | 测试连通性 |
| GET | `/api/usage` | 用量列表 |
| GET | `/api/usage/stats` | 用量统计 |
| GET | `/api/usage/daily` | 每日趋势 |

## 功能

- **格式翻译** — Anthropic ↔ OpenAI Chat 互译，包含流式 SSE
- **供应商管理** — Web 面板 CRUD，一键测试连通性、拉取模型列表
- **用量追踪** — 按供应商/模型/时间维度统计 Token
- **多用户隔离** — 每人独立管理自己的供应商
- **熔断保护** — 连续失败自动熔断

## 技术栈

后端 Go + Gin，数据库 SQLite（WAL，纯 Go 无 CGO），前端 React 18 + TypeScript + Vite + Tailwind CSS。
