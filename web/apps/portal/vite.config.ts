import { createViteConfig } from '@website/config/vite';

// 门户 dev server 在本地充当 www 网关：同时运行 npm run dev:plan 后，
// 访问 http://localhost:5175/my-plan-step/ 即可模拟线上同域访问。新增子系统时在此追加其页面与 API 两条代理。
export default createViteConfig({
  base: '/',
  port: 5175,
  proxy: {
    '/api/portal': 'http://127.0.0.1:8082',
    '/api/auth': 'http://127.0.0.1:8080',
    '/my-plan-step': 'http://127.0.0.1:5174',
    '/api/my-plan-step': 'http://127.0.0.1:8081',
  },
});
