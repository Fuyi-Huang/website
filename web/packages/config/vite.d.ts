import type { ProxyOptions, UserConfig } from 'vite';

export interface AppViteOptions {
  /**
   * 部署路径前缀，必须与子应用 code 一致：'/'（门户）或 '/<code>/'（如 '/my-plan-step/'）。
   * 构建产物中的资源路径、import.meta.env.BASE_URL 都基于此值。
   */
  base?: string;
  /** 本地开发端口，规划见 docs/subapp-guide.md */
  port: number;
  /** 开发代理：key 为路径前缀，value 为目标地址或完整 ProxyOptions */
  proxy?: Record<string, string | ProxyOptions>;
  /** 需要额外覆盖的 Vite 配置，会通过 mergeConfig 深度合并 */
  overrides?: UserConfig;
}

export declare function createViteConfig(options: AppViteOptions): UserConfig;
