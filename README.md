# Website Monorepo（应用中心门户 + Guard-Dog SSO + 子系统）

统一单仓库工程：`www.xxx.com` 为**应用中心门户**，各子系统挂载在 `www.xxx.com/<code>/` 下（如 `/my-plan-step/` 步履印记），统一由 **Guard-Dog SSO**（`sso.xxx.com`）认证。
后端采用微服务（每个子系统使用独立进程和独立数据库），前端采用多应用架构，公共能力分别沉淀在 `server/pkg` 与 `web/packages`。

> 📘 **新增子系统请严格按照 [docs/subapp-guide.md](docs/subapp-guide.md) 执行**；公共能力参考 [docs/backend-pkg.md](docs/backend-pkg.md) 与 [docs/frontend-packages.md](docs/frontend-packages.md)。

## 目录结构

```text
website/
├── server/                       # 统一 Go 后端模块 (module website/server)
│   ├── cmd/
│   │   ├── sso/main.go           # Guard-Dog SSO (:8080)
│   │   ├── plan/main.go          # 步履印记 my-plan-step (:8081)
│   │   └── portal/main.go        # 应用中心门户 (:8082)
│   ├── pkg/                      # 跨服务公共包（见 docs/backend-pkg.md）
│   │   ├── config/               # YAML + ${ENV} 配置加载
│   │   ├── database/             # MySQL 配置 / 连接池 / StringSlice
│   │   ├── migrate/              # goose 版本化迁移
│   │   ├── httpserver/           # 统一 Gin 引擎 + 优雅启停
│   │   ├── response/             # 统一 JSON 信封 { code, message?, data? }
│   │   ├── security/             # SecurityHeaders + CORS/CSRF + InternalOnly
│   │   ├── ssoauth/              # SSO 鉴权中间件 / MeHandler
│   │   └── apicontract/          # 路由与 OpenAPI 契约一致性校验
│   ├── internal/{sso,plan,portal}/
│   ├── api/openapi/              # 接口契约 plan.yaml / portal.yaml（前端类型由此生成）
│   ├── migrations/{sso,plan,portal}/   # 版本化迁移 NNNNN_xxx.sql
│   └── configs/*.example.yaml
├── web/                          # npm workspaces（见 docs/frontend-packages.md）
│   ├── packages/
│   │   ├── shared/               # @website/shared：API Client / SSO 跳转
│   │   ├── auth/                 # @website/auth：AuthProvider / RequireAuth / RequireRole
│   │   ├── ui/                   # @website/ui：主题 / Toast / Button / Modal ...
│   │   └── config/               # @website/config：createViteConfig / tsconfig
│   └── apps/
│       ├── portal/               # 应用中心门户 + /admin 入口管理 (:5175, base /)
│       ├── plan/                 # 步履印记 (:5174, base /my-plan-step/)
│       └── sso/                  # SSO 登录与安全中心 (:5173)
├── deploy/                       # Dockerfile.* / docker-compose.yml / nginx.example.conf（方案 A）/ mysql-init
├── docs/                         # subapp-guide / backend-pkg / frontend-packages / sso-design
├── .cursor/rules/                # AI 协作项目规则
└── Makefile
```

## 服务端口规划

| 模块 | code / 路径 | 后端端口 | 前端开发端口 | 数据库 |
| :--- | :--- | :--- | :--- | :--- |
| 应用中心门户 | `/`（API `/api/portal`） | `:8082` | `:5175` | `website_portal` |
| 步履印记 | `/my-plan-step/` | `:8081` | `:5174` | `my_plan_step` |
| Guard-Dog SSO | `sso.xxx.com` | `:8080` | `:5173` | `guard_dog_sso` |

## 统一 API 契约规范

所有后端服务（SSO 与主站）均通过 `server/pkg/response` 返回一致的 JSON 信封：

- 成功：`{ "code": "OK", "data": ... }`（HTTP `200` / `201`）
- 失败：`{ "code": "BAD_REQUEST" | "UNAUTHORIZED" | "FORBIDDEN" | "NOT_FOUND" | "CONFLICT" | ..., "message": "...", "data"?: ... }`
- 健康检查：统一暴露 `GET /healthz`
- 状态修改接口（`POST/PUT/PATCH/DELETE`）统一受 `pkg/security.CORSAndCSRF` 保护，前端通过 `@website/shared` 自动携带 `credentials: 'include'` 与 `X-Requested-With: fetch`。

## 主站打通 SSO 鉴权说明

`server/cmd/plan` 已接入 `pkg/ssoauth` 中间件，并完成按 `user_id`（对应 SSO `users.id`）的多用户数据隔离：

- `sso.mode: verify`（默认）：读取 `gd_sid` Cookie 并请求 SSO 内网 `/internal/auth/verify`（支持本地短缓存 `cache_ttl`）。
- `sso.mode: gateway`：配合 Nginx `auth_request`，直接信任网关注入的 `X-User-Id`、`X-Username`、`X-Nickname`、`X-User-Roles`（推荐配合 `internal_auth_token`）。
- `sso.mode: auto`：优先读取可信网关头，未提供时回退调用 `verify_url`。
- `sso.mode: disabled`：仅用于无 SSO 的本地离线调试，自动注入 `dev_user_id` / `dev_roles`。

## 快速启动

```bash
# 1. 准备配置文件（*.yaml 已被 .gitignore 忽略，切勿提交敏感密钥；支持 ${ENV:-default} 占位）
cp server/configs/sso.example.yaml    server/configs/sso.yaml
cp server/configs/plan.example.yaml   server/configs/plan.yaml
cp server/configs/portal.example.yaml server/configs/portal.yaml

# 2. 启动基础依赖（MySQL 首次启动时仅建库，表结构由各服务启动时的版本化迁移创建）
docker compose -f deploy/docker-compose.yml up -d mysql redis

# 3. 启动后端
make dev-sso-server
make dev-plan-server
make dev-portal-server

# 4. 安装并启动前端
make install-web
make dev-sso-web
make dev-plan-web
make dev-portal-web     # 访问 http://localhost:5175/ ，门户 dev server 会代理 /my-plan-step 实现同域联调
```

## 常用命令

| 命令 | 说明 |
| :--- | :--- |
| `make gen-api` | 由 `server/api/openapi/*.yaml` 重新生成前端 `src/api/schema.d.ts` |
| `make ci` | 后端 test + vet + build，前端 typecheck + build |
| `docker compose -f deploy/docker-compose.yml up -d --build` | 全栈启动（Nginx 方案 A，需在 `deploy/certs` 中放置 mkcert 证书） |
