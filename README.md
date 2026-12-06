# Website Monorepo（Guard-Dog SSO + MyPlanStep 主站）

统一单仓库工程：将 **Guard-Dog SSO 统一认证中心** 与 **MyPlanStep（步履印记）旅行足迹与行程规划主站** 整合到同一个代码库中，共享 API 契约、安全防线与 SSO 登录鉴权能力。

## 目录结构

```text
website/
├── server/                       # 统一 Go 后端模块 (module website/server)
│   ├── cmd/
│   │   ├── sso/main.go           # Guard-Dog SSO 服务入口 (:8080)
│   │   └── plan/main.go          # MyPlanStep 主站服务入口 (:8081)
│   ├── pkg/                      # 跨服务共享基础包
│   │   ├── response/             # 统一 JSON 响应契约 { code, message?, data? }
│   │   ├── security/             # 统一 SecurityHeaders + CORS/CSRF + InternalOnly
│   │   └── ssoauth/              # 通用 SSO 鉴权中间件（verify / gateway / auto / disabled）
│   ├── internal/
│   │   ├── sso/                  # SSO 认证业务（config / crypto / handler / middleware / model / notifier / repository / router / service）
│   │   └── plan/                 # 主站业务（多用户 user_id 隔离 + SSO 鉴权）
│   ├── migrations/
│   │   ├── sso/                  # SSO 建表迁移脚本
│   │   └── plan/                 # 主站多用户建表脚本
│   └── configs/
│       ├── sso.example.yaml      # SSO 配置模板
│       └── plan.example.yaml     # 主站配置模板
├── web/                          # 统一前端 npm workspaces
│   ├── packages/shared/          # @website/shared（统一 API Client / SSO 跳转 / Toast）
│   └── apps/
│       ├── sso/                  # SSO 登录与安全中心 (:5173)
│       └── plan/                 # MyPlanStep 主站 (:5174)
├── deploy/                       # Dockerfiles / docker-compose.yml / nginx.example.conf
├── docs/                         # 架构设计文档（sso-design.md）
└── Makefile
```

## 服务端口规划

| 模块 | 后端端口 | 前端开发端口 | 域名示例 |
| :--- | :--- | :--- | :--- |
| Guard-Dog SSO | `:8080` | `:5173` | `https://sso.local.test` |
| MyPlanStep 主站 | `:8081` | `:5174` | `https://plan.local.test` |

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
- `sso.mode: disabled`：仅用于无 SSO 的本地离线调试，自动注入 `dev_user_id`。

## 快速启动

```bash
# 1. 准备配置文件（*.yaml 已被 .gitignore 忽略，切勿提交敏感密钥）
cp server/configs/sso.example.yaml server/configs/sso.yaml
cp server/configs/plan.example.yaml server/configs/plan.yaml

# 2. 启动基础依赖或全栈容器
docker compose -f deploy/docker-compose.yml up -d mysql redis

# 3. 启动后端
make dev-sso-server
make dev-plan-server

# 4. 安装并启动前端
make install-web
make dev-sso-web
make dev-plan-web
```
