# 子应用（子系统）接入规范

本文是新增子系统的**唯一标准流程**。以「步履印记（my-plan-step）」为参照实现，以「应用中心门户（portal）」为最小模板。

- 后端公共能力：[backend-pkg.md](./backend-pkg.md)
- 前端公共能力：[frontend-packages.md](./frontend-packages.md)
- SSO 设计：[sso-design.md](./sso-design.md)

---

## 1. 架构约定

```text
https://www.xxx.com/                    门户（web/apps/portal，Nginx 目录 apps/_portal）
https://www.xxx.com/<code>/             子系统前端（web/apps/<app>，Nginx 目录 apps/<code>）
https://www.xxx.com/api/<code>/...      子系统后端（独立微服务 cmd/<svc>，Nginx map 登记）
https://sso.xxx.com/                    Guard-Dog SSO（独立子域，全站共享 .xxx.com 会话 Cookie）
```

- **一个子系统 = 一个 code**。code 同时决定：前端路径 `/<code>/`、Vite `base`、Nginx 静态目录名、API 前缀 `/api/<code>/`、门户入口 `entryUrl`。
- code 规则：2~64 位小写字母、数字、中划线，以字母开头，例如 `my-plan-step`。保留字不可用：`api / assets / admin / internal / healthz / login / static`，以及任何以 `_` 开头的名字。
- 后端采用**微服务**：每个子系统使用独立进程、独立 database、独立配置文件，公共能力全部来自 `server/pkg`。
- 前端采用**多应用**：每个子系统是独立的 Vite SPA，公共能力全部来自 `web/packages`。

### 端口与资源分配表（新增时在此登记）

| 子系统 | code | 后端服务 / 端口 | 前端 dev 端口 | 数据库 |
| :--- | :--- | :--- | :--- | :--- |
| Guard-Dog SSO | （sso 子域） | `sso-server` :8080 | 5173 | `guard_dog_sso` |
| 步履印记 | `my-plan-step` | `plan-server` :8081 | 5174 | `my_plan_step` |
| 应用中心门户 | （根路径 /）API 为 `portal` | `portal-server` :8082 | 5175 | `website_portal` |
| 下一个子系统 | `<code>` | `<svc>-server` :8083 | 5176 | `<code 下划线形式>` |

---

## 2. 目录模板

```text
server/
├── cmd/<svc>/main.go                    # 入口：config.Load → repository.InitMySQL → router.Setup → httpserver.Run
├── internal/<svc>/
│   ├── config/config.go (+_test.go)     # 组合 database.MySQLConfig / ssoauth.FileConfig / security.FileConfig
│   ├── model/                           # GORM 模型（JSON 数组列使用 database.StringSlice）
│   ├── dto/                             # 请求体
│   ├── repository/                      # InitMySQL（含 migrate.Up）+ 仓储实现
│   ├── service/                         # 业务逻辑与参数校验，依赖 repository 接口
│   ├── handler/                         # Gin handler，只做绑定与 response.* 输出
│   └── router/router.go (+_test.go)     # httpserver.NewEngine + 路由；测试中包含 apicontract 校验
├── migrations/<svc>/00001_init.sql + embed.go
├── api/openapi/<svc>.yaml               # 接口契约（并在 api/openapi/embed.go 中登记）
└── configs/<svc>.example.yaml

web/apps/<app>/
├── package.json        # name: @website/<app>；scripts 包含 dev / gen:api / typecheck / build
├── vite.config.ts      # createViteConfig({ base: '/<code>/', port, proxy })
├── tsconfig.json       # extends ../../tsconfig.base.json
├── index.html
└── src/
    ├── main.tsx / App.tsx       # ToastProvider > AuthProvider(meUrl) > BrowserRouter(basename=BASE_URL)
    ├── index.css                # @import "tailwindcss"; @import "@website/ui/theme.css";
    ├── api/schema.d.ts          # gen:api 生成，禁止手改
    ├── api/client.ts            # createApiClient({ baseUrl: '/api/<code>' }) + schema 类型别名
    ├── layout/ pages/ components/ state/
```

---

## 3. 接入步骤 Checklist

### 3.1 后端

1. 在端口分配表中登记 code、端口和数据库名。
2. 复制 `internal/portal` 的结构作为起点（它是最小的完整实现）：
   - `config.Load` 先设默认值，再调用 `pkgconfig.LoadYAML`；
   - `repository.InitMySQL` 使用 `database.OpenGorm`，并在 `ShouldAutoMigrate()` 为真时执行 `migrate.Up(ctx, sqlDB, <svc>migrations.FS)`；
   - `router.Setup` 使用 `httpserver.NewEngine`，路由全部挂在 `/api/<code>` 下；
   - 必须提供 `GET /api/<code>/me` → `auth.MeHandler()`；
   - 业务接口挂 `auth.RequireAuth()`，管理接口额外挂 `ssoauth.RequireRole(role)`；
   - 数据按 `ssoauth.MustIdentity(c).UserID` 隔离。
3. 新建 `migrations/<svc>/00001_init.sql`（包含 `-- +goose Up`）和 `embed.go`。
4. 编写 `api/openapi/<svc>.yaml`，在 `api/openapi/embed.go` 中登记，并在 router 测试中加入：

   ```go
   func TestRoutesMatchOpenAPI(t *testing.T) {
       apicontract.AssertMatches(t, Setup(deps), openapi.<Svc>, "/api/<code>/")
   }
   ```

5. 编写 `configs/<svc>.example.yaml`（密钥使用 `${ENV:-占位}`），并加上加载该文件的 config 单测。
6. `cd server && go vet ./... && go test ./...` 全部通过。

### 3.2 前端

1. 以 `web/apps/portal` 为模板创建 `web/apps/<app>`，修改 `package.json` 的 name、`gen:api` 的契约路径，以及 `vite.config.ts` 的 `base`、`port`、`proxy`。
2. `cd web && npm install && npm run gen:api --workspace=@website/<app>`。
3. `api/client.ts` 中的类型全部来自 `schema.d.ts`，请求统一使用 `createApiClient`。
4. 登录态统一使用 `@website/auth`，通用 UI 统一使用 `@website/ui`；缺什么先补到公共包里。
5. 站内跳回门户使用原生 `<a href="/">`，因为门户位于当前 `basename` 之外。
6. 在 `apps/portal/vite.config.ts` 中追加两条代理：`'/<code>'` 指向前端 dev 端口、`'/api/<code>'` 指向后端端口，用于本地模拟同域访问。
7. `npm run typecheck && npm run build` 全部通过，并确认 `dist/index.html` 中的资源路径以 `/<code>/assets/` 开头。

### 3.3 部署

1. 新增 `deploy/Dockerfile.<svc>`（复制 `Dockerfile.portal`，修改 `cmd` 路径和端口）。
2. `deploy/docker-compose.yml` 中新增 `<svc>-server` 服务，并挂载 `configs/<svc>.yaml`。
3. `deploy/mysql-init/01-databases.sql` 中追加 `CREATE DATABASE IF NOT EXISTS ...`（已有环境需手动建库）。
4. `deploy/Dockerfile.web` 中追加：`COPY --from=builder /src/web/apps/<app>/dist /usr/share/nginx/html/apps/<code>`。
5. 有后端时，在 `deploy/nginx.example.conf` 中追加**两行**：

   ```nginx
   upstream <svc>_backend { server <svc>-server:8083; keepalive 16; }
   map $api_code $api_upstream { ... <code> <svc>_backend; }
   ```

   纯前端子系统不需要修改 Nginx。
6. 后端 `security.allowed_origins` 通常无需修改（`root_domain` 已经覆盖 `www`）；如需本地 dev 端口，追加 `http://localhost:<port>`。

### 3.4 门户登记

以 admin 角色登录 `https://www.xxx.com/admin` →「新增入口」：编码填 `<code>`，入口地址会自动填为 `/<code>/`，再选择图标、状态和可见角色。可以先用「敬请期待」状态预告，部署完成后切换为「已上线」。

---

## 4. 本地开发联调

```bash
make dev-portal-server   # :8082
make dev-plan-server     # :8081（以及其他子系统后端）
make dev-plan-web        # :5174/my-plan-step/
make dev-portal-web      # :5175，门户 dev server 充当 www 网关
```

浏览器访问 `http://localhost:5175/` 即可在同域下完成「门户 → 子系统 → 返回门户」的全流程。
没有 SSO 环境时，把服务配置中的 `sso.mode` 设为 `disabled`，配合 `dev_roles: ["user","admin"]` 即可调试管理端（**仅限本地**）。

---

## 5. Nginx 方案 A 说明（deploy/nginx.example.conf）

| location | 作用 |
| :--- | :--- |
| `^~ /internal/` | 一律 `deny`。`^~` 保证它优先于所有正则 location |
| `~ ^/api/(?<api_code>…)/` | 通过 `map $api_code $api_upstream` 白名单转发；未登记的 code 返回 404；同时清空客户端伪造的 `X-User-*` 头 |
| `~ ^/([a-z0-9-]+/)?assets/` | 带 hash 的构建产物，缓存 30 天并标记 `immutable` |
| `~ ^/(?<bare_code>…)$` | `/<code>` 缺少结尾斜杠时，若子系统目录存在则 301 补齐，否则交给门户 |
| `~ ^/(?<app_code>…)/` | 回退到子系统的 `index.html`；目录不存在时回退到门户 |
| `/` | 门户（`apps/_portal`） |

注意事项：

- `try_files` 的最后一项必须是 `=404`。否则最后一项会被当作 URI 做内部重定向，`/_portal/index.html` 再次命中 `location /`，导致重定向死循环（500）。这个问题已在自测中复现并修复。
- 门户目录以 `_` 开头，不会被 `/<code>/` 正则匹配，因此无法被直接当作子系统访问。
- `http2 on;` 需要 Nginx ≥ 1.25.1（Docker 镜像使用 `nginx:1.27-alpine`）；旧版本改为 `listen 443 ssl http2;`。
- 所有 `index.html` 返回 `Cache-Control: no-cache`，保证发布后立即生效。

---

## 6. 数据库迁移规范

- 一个服务一个 database，一个目录 `server/migrations/<svc>/`，版本号使用 5 位递增数字。
- 已合并的迁移文件**禁止修改**，变更一律追加新文件；尽量提供 `-- +goose Down`。
- 不要使用 GORM `AutoMigrate`，也不要在启动代码中手写 DDL（plan 中针对历史库的 `user_profiles.id → user_id` 兼容处理是唯一的例外）。
- 基线迁移使用 `CREATE TABLE IF NOT EXISTS`，以兼容已存在的库。

---

## 7. 上线前自测清单

- [ ] `go test ./...`（包含 `apicontract`）与 `npm run typecheck && npm run build` 全部通过。
- [ ] 服务首次启动日志出现 `[migrate] applied 00001_…`，重启后不再出现。
- [ ] `curl /healthz` 返回 `{"code":"OK"}`；不带 Cookie 请求 `/api/<code>/me` 返回 401 和 `login_url`。
- [ ] 写接口不带 `X-Requested-With` 头时返回 403（CSRF 防护生效）。
- [ ] 通过 Nginx 访问 `/<code>`（301）、`/<code>/`、`/<code>/深层路由`（刷新不 404）、`/<code>/assets/*`（长缓存），以及 `/api/<code>/...`。
- [ ] 门户首页卡片可正常跳转，子系统内「返回应用中心」可回到门户。
