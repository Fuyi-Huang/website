// 所有前端子应用共用的 Vite 配置工厂，类型声明见 vite.d.ts。
// 用法（apps/<app>/vite.config.ts）：
//   export default createViteConfig({ base: '/my-plan-step/', port: 5174, proxy: { '/api/my-plan-step': 'http://127.0.0.1:8081' } });
import { defineConfig, mergeConfig } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';

/** @param {import('./vite').AppViteOptions} options */
export function createViteConfig(options) {
  const { base = '/', port, proxy = {}, overrides = {} } = options;
  if (!base.startsWith('/') || !base.endsWith('/')) {
    throw new Error(`[createViteConfig] base 必须以 / 开头并以 / 结尾，当前为 "${base}"`);
  }

  /** @type {Record<string, import('vite').ProxyOptions>} */
  const serverProxy = {};
  for (const [prefix, target] of Object.entries(proxy)) {
    serverProxy[prefix] =
      typeof target === 'string' ? { target, changeOrigin: true, ws: true } : { changeOrigin: true, ...target };
  }

  return mergeConfig(
    defineConfig({
      base,
      plugins: [react(), tailwindcss()],
      build: {
        outDir: 'dist',
        emptyOutDir: true,
      },
      server: {
        port,
        strictPort: true,
        host: true,
        proxy: serverProxy,
      },
      preview: {
        port,
        strictPort: true,
      },
    }),
    overrides,
  );
}
