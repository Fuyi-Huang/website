import { createViteConfig } from '@website/config/vite';

export default createViteConfig({
  base: '/my-plan-step/',
  port: 5174,
  proxy: {
    '/api/my-plan-step': 'http://127.0.0.1:8081',
    '/api/auth': 'http://127.0.0.1:8080',
  },
});
