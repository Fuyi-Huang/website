# 后端公共包（server/pkg）使用手册

所有微服务（`cmd/sso`、`cmd/plan`、`cmd/portal` 以及以后新增的子系统）共用 `server/pkg` 下的基础能力。
**新增服务前先读本文档；pkg 已提供的能力禁止在 `internal/<service>` 中重新实现。**
修改或新增 pkg 时，必须同步更新本文档与对应单元测试。

| 包 | 职责 | 典型调用方 |
| :--- | :--- | :--- |
| `pkg/config` | YAML 加载 + `${ENV}` 环境变量展开 + 取值工具 | 各服务 `internal/<svc>/config` |
| `pkg/database` | MySQL 配置结构、GORM / `database/sql` 连接池、`StringSlice` JSON 列、唯一键冲突判断 | 各服务 `repository` |
| `pkg/migrate` | 基于 goose 的版本化迁移（embed FS） | 各服务 `repository.InitMySQL` |
| `pkg/httpserver` | 统一 Gin 引擎（中间件 / `/healthz` / 404）+ 优雅启停 | 各服务 `router` 与 `cmd` |
| `pkg/response` | 统一 JSON 信封 `{ code, message?, data? }` | 所有 handler |
| `pkg/security` | 安全响应头、跨子域 CORS + CSRF、`/internal` 访问控制、`security:` 配置段 | `httpserver.NewEngine`、SSO |
| `pkg/ssoauth` | 业务服务接入 SSO：`RequireAuth` / `OptionalAuth` / `RequireRole` / `MeHandler`、`sso:` 配置段 | 除 SSO 外的所有业务服务 |
| `pkg/apicontract` | 校验 Gin 路由与 OpenAPI 契约一致 | 各服务 router 测试 |

---

## pkg/config

```go
cfg := &Config{Server: ServerConfig{Port: 8082}}      // 先填默认值
if err := pkgconfig.LoadYAML(path, cfg); err != nil {} // YAML 中未出现的字段保留默认值
```

- `LoadYAML(path, out)` / `ParseYAML(data, out)`：解析前展开环境变量占位符：
  - `${VAR}`：未设置时为空字符串；
  - `${VAR:-default}`：未设置或为空时使用 `default`。
- `Duration(raw, fallback)`：解析 `"5s"`、`"15m"`，为空或非法时返回 fallback。
- `String(val, fallback)`：去空白后为空则返回 fallback。

约定：密钥类配置（DB 密码、COS/SMS 密钥、`internal_auth_token`）在 `*.example.yaml` 中写成 `${XXX:-占位值}`，生产环境通过环境变量注入。

## pkg/database

```go
type Config struct {
    MySQL database.MySQLConfig `yaml:"mysql"`
}
cfg.MySQL = database.DefaultMySQLConfig("website_portal") // 默认值：127.0.0.1:3306 root，连接池 20/5/30min

db, err := database.OpenGorm(ctx, cfg.MySQL, debug)  // GORM（业务服务推荐）
sqlDB, err := database.OpenSQL(ctx, cfg.MySQL)       // 原生 database/sql（SSO 使用）
```

- `MySQLConfig` 的 YAML 字段：`host / port / user / password / database / dsn / max_open_conns / max_idle_conns / conn_max_lifetime_min / auto_migrate`。设置 `dsn` 时忽略其他连接字段。
- `ShouldAutoMigrate()`：`auto_migrate` 未配置时默认 `true`。
- `StringSlice`：MySQL `JSON` 列中的字符串数组；`nil` 会写入为 `[]`，并序列化为 `[]`，前端永远拿不到 `null`。
- `IsDuplicateKey(err)`：判断 MySQL 1062 唯一键冲突，repository 用它把错误转换为业务层的 `ErrConflict`。

## pkg/migrate

```go
import planmigrations "website/server/migrations/plan"

sqlDB, _ := gormDB.DB()
err := migrate.Up(ctx, sqlDB, planmigrations.FS)
```

- 迁移文件位于 `server/migrations/<service>/NNNNN_描述.sql`，同目录的 `embed.go` 用 `//go:embed *.sql` 暴露 `FS`。
- 文件格式（goose）：

  ```sql
  -- +goose Up
  ALTER TABLE `portal_apps` ADD COLUMN `category` VARCHAR(32) NOT NULL DEFAULT '';

  -- +goose Down
  ALTER TABLE `portal_apps` DROP COLUMN `category`;
  ```

- 版本记录保存在各服务数据库的 `goose_db_version` 表中，重复启动不会重复执行。
- 规则：**已发布的迁移文件禁止修改**，只能追加更大的版本号；不要在代码中使用 GORM `AutoMigrate`；含存储过程或触发器的语句用 `-- +goose StatementBegin / StatementEnd` 包裹。
- 每个服务使用独立的 database，库本身由部署脚本创建（`deploy/mysql-init/01-databases.sql`），迁移只负责表结构。

## pkg/httpserver

```go
r := httpserver.NewEngine(httpserver.EngineOptions{
    Service:            "portal",               // 写入 /healthz 响应
    CORS:               cfg.Security.CORS(cfg.IsRelease()),
    MaxMultipartMemory: 5 << 20,                // 可选
    HealthCheck:        sqlDB.PingContext,      // 可选，失败时 /healthz 返回 500
})
api := r.Group("/api/portal")
// ...注册路由

if err := httpserver.Run(r, httpserver.Options{Name: "Portal", Addr: ":8082"}); err != nil {
    log.Printf("server error: %v", err)
}
```

- `NewEngine` 已挂载：`gin.Logger`、`gin.Recovery`、`security.SecurityHeaders`、`security.CORSAndCSRF`、`GET /healthz`，以及统一 404（`{"code":"NOT_FOUND"}`）。**不要再手动 `gin.New()` 并重复挂这些中间件。**
- `Run` 阻塞运行，收到 `SIGINT` / `SIGTERM` 后优雅关闭并返回；调用方通过 `defer` 释放 DB 等资源。默认超时：读写 30s、空闲 60s、关闭 10s。

## pkg/response

```go
response.OK(c, data)            // 200 {"code":"OK","data":...}
response.Created(c, data)       // 201
response.BadRequest(c, "message") / Unauthorized / Forbidden / NotFound / Conflict / InternalError
response.Fail(c, http.StatusRequestEntityTooLarge, response.CodeUploadInvalid, "message")
response.Abort(...) / AbortWithData(...)   // 中间件中使用
```

- 错误码常量：`OK / BAD_REQUEST / UNAUTHORIZED / FORBIDDEN / NOT_FOUND / CONFLICT / RATE_LIMITED / UPLOAD_INVALID / INTERNAL_ERROR`，需要新增时在此包里统一添加。
- `InternalError` 的 message 不要拼接原始 `err.Error()` 返回给前端（会暴露 SQL 或内部细节），应写服务端日志并返回通用文案。

## pkg/security

- `FileConfig`（YAML `security:` 段）：`root_domain / base_url / allowed_origins / allow_http_origin`；`FileConfig.CORS(releaseMode)` 转换为中间件配置。在非 release 模式下默认允许 http Origin，方便本地 Vite 调试。
- `CORSAndCSRF`：对 `/api/` 下的 `POST / PUT / PATCH / DELETE` 强制校验 Origin 或 Referer（必须属于 root_domain 或白名单），并要求带 `X-Requested-With` 或 `X-CSRF-Token` 头。前端统一由 `@website/shared` 的 `apiRequest` 自动带上，无需手写。
- `InternalOnly(token)`：保护 `/internal/*` 端点。配置了 token 时校验 `X-Internal-Token`，否则只允许私网和本机 IP 访问。

## pkg/ssoauth

```go
auth := ssoauth.NewAuthenticator(cfg.SSO.ToConfig())   // cfg.SSO 为 ssoauth.FileConfig（YAML sso: 段）

api.GET("/apps", auth.OptionalAuth(), h.List)           // 匿名可访问，已登录时注入身份
authed := api.Group("", auth.RequireAuth())             // 未登录返回 401 + data.login_url
authed.GET("/me", auth.MeHandler())                     // 统一的当前用户接口，供 @website/auth 使用
admin := authed.Group("/admin", ssoauth.RequireRole("admin"))

id := ssoauth.MustIdentity(c)                           // handler 中获取 UserID / Roles
```

- `mode`：`verify`（调用 SSO 内网 verify 接口，默认）、`gateway`（信任 Nginx `auth_request` 注入的身份头）、`auto`、`disabled`（仅限本地离线调试，此时注入 `dev_user_id / dev_roles`）。
- 业务数据一律按 `id.UserID` 隔离，禁止信任前端传入的 user_id。
- 每个子系统都必须提供 `GET /api/<code>/me`，并直接挂 `auth.MeHandler()`，不要自己实现。

## pkg/apicontract

```go
func TestRoutesMatchOpenAPI(t *testing.T) {
    apicontract.AssertMatches(t, Setup(deps), openapi.Portal, "/api/portal/")
}
```

- 遍历 Gin 已注册的路由，与 `server/api/openapi/<service>.yaml` 中的 `paths` 双向比对。新增接口但未写进契约，或契约里有但没有实现，测试都会失败。
- 契约文件通过 `server/api/openapi/embed.go` 内嵌，新增服务时在其中追加一个变量。
