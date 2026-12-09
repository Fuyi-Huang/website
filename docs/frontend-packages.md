# 前端公共包（web/packages）使用手册

所有前端子应用（`web/apps/*`）共用以下 workspace 包。**新应用先读本文档；公共包已提供的能力禁止在应用内重复实现。**
修改或新增公共包时同步更新本文档。

| 包 | 职责 |
| :--- | :--- |
| `@website/shared` | 统一 API 请求（信封解包、`credentials`、CSRF 头、401 回调）、SSO 跳转工具 |
| `@website/auth` | 登录态：`AuthProvider` / `useAuth` / `RequireAuth` / `RequireRole` / `LoginRequired` |
| `@website/ui` | 全站主题 `theme.css`、Toast、Button、Modal、PageLoading、EmptyState、SectionHeader、SiteFooter |
| `@website/config` | `createViteConfig()` 统一 Vite 配置，以及 `tsconfig.app.json` 统一 TS 配置 |

---

## @website/config

```ts
// apps/<app>/vite.config.ts
import { createViteConfig } from '@website/config/vite';

export default createViteConfig({
  base: '/my-plan-step/',          // 必须是 '/<code>/'，与 Nginx 目录、门户 entryUrl 一致；门户为 '/'
  port: 5174,                      // 端口规划见 docs/subapp-guide.md
  proxy: {
    '/api/my-plan-step': 'http://127.0.0.1:8081',
    '/api/auth': 'http://127.0.0.1:8080',
  },
});
```

- 内置 React、Tailwind v4 插件，`outDir: dist`，`strictPort`，代理默认开启 `changeOrigin` 和 `ws`。
- `base` 不合法（没有以 `/` 开头或结尾）时直接抛错。
- 应用的 `tsconfig.json` 只需 `extends: "../../tsconfig.base.json"`，后者继承自 `@website/config/tsconfig.app.json`（已包含 `vite/client` 类型）。

## @website/ui

```css
/* apps/<app>/src/index.css */
@import "tailwindcss";
@import "@website/ui/theme.css";   /* 主题变量、paper-grain / paper-card / editorial-input / font-serif-editorial；同时让 Tailwind 扫描 ui 包 */
```

```tsx
import { Button, EmptyState, Modal, PageLoading, SectionHeader, SiteFooter, ToastProvider, useToast } from '@website/ui';

const { notify } = useToast();
notify('保存成功');            // success
notify('保存失败', 'error');

<Button variant="primary | accent | outline | ghost | danger" size="sm | md" loading icon={<Plus />}>新增</Button>
<Modal open title="编辑" onClose={close} footer={<Button>保存</Button>} widthClass="max-w-4xl">...</Modal>
<SiteFooter extra={<span>数据已同步</span>}>品牌文案</SiteFooter>   {/* 统一 ICP 备案页脚 */}
```

- 新的通用组件先放进 `@website/ui`，再在应用中使用；应用目录只放业务组件。
- 不要在应用的 CSS 中重复定义主题变量和 `paper-*` 等工具类。

## @website/auth

```tsx
// App.tsx：Provider 顺序固定为 ToastProvider > AuthProvider > Router
<ToastProvider>
  <AuthProvider meUrl="/api/<code>/me">               {/* 后端挂 ssoauth.MeHandler() */}
    <BrowserRouter basename={import.meta.env.BASE_URL}>
      ...
    </BrowserRouter>
  </AuthProvider>
</ToastProvider>

// 页面守卫
<RequireAuth title="请先登录" description="...">...</RequireAuth>
<RequireAuth onError="render">...</RequireAuth>         {/* 后端不可达时仍渲染，由应用降级（如离线演示） */}
<RequireRole role="admin">...</RequireRole>

// 组件内
const { status, user, hasRole, login, logout, refresh } = useAuth();   // status: loading | authenticated | anonymous | error
displayName(user);
```

- `logout()` 会调用 `${user.ssoBaseUrl}/api/auth/logout` 清除全站会话，然后跳转到 SSO 登录页。
- 不要在应用里自行请求 `/me` 或手写 401 跳转逻辑。

## @website/shared

```ts
import { createApiClient } from '@website/shared';
const client = createApiClient({ baseUrl: '/api/<code>' });
client.request<T>('/items', { method: 'POST', body });   // 自动 JSON 序列化；FormData 直接透传
```

- 返回值是信封中的 `data`；非 `OK` 时抛出 `ApiError(status, code, message, data)`。
- 自动带上 `credentials: 'include'` 和 `X-Requested-With: fetch`，满足后端 CSRF 校验。
- `buildSSOLoginUrl / buildSSOSecurityUrl / redirectToSSOLogin` 用于 SSO 跳转。

## API 类型生成（OpenAPI）

- 契约文件：`server/api/openapi/<service>.yaml`，前后端字段以此为准。
- 生成命令：`npm run gen:api --workspace=@website/<app>`（或在 `web/` 下执行 `npm run gen:api` 生成全部），输出到 `apps/<app>/src/api/schema.d.ts`，并提交到仓库。
- 使用方式：

  ```ts
  import type { components } from './schema';
  export type PortalApp = components['schemas']['PortalApp'];
  ```

- **禁止**在前端手写与后端响应重复的接口类型；字段变更的顺序是：先改契约 → 运行 `gen:api` → 修改前后端代码 → 后端 `apicontract` 测试与前端 `typecheck` 都通过。
