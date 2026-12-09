import type { ReactNode } from 'react';
import { Lock, LogIn, RefreshCw, ShieldAlert, WifiOff } from 'lucide-react';
import { Button, PageLoading } from '@website/ui';
import { useAuth } from './AuthProvider';

function StatusCard({ icon, title, description, children }: {
  icon: ReactNode;
  title: string;
  description: string;
  children?: ReactNode;
}) {
  return (
    <div className="mx-auto flex min-h-[58vh] max-w-md flex-col items-center justify-center text-center">
      <div className="w-full rounded-3xl border border-[#E6DFD3] bg-white/95 p-8 shadow-[0_20px_50px_-28px_rgba(30,36,33,0.28)]">
        <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-[#2F5D50]/12 text-[#2F5D50]">
          {icon}
        </div>
        <h2 className="mt-4 font-serif-editorial text-2xl font-bold text-[#1E2421]">{title}</h2>
        <p className="mt-2 text-sm leading-relaxed text-[#6B746F]">{description}</p>
        {children && <div className="mt-6 flex flex-col gap-2.5">{children}</div>}
      </div>
    </div>
  );
}

export interface LoginRequiredProps {
  title?: string;
  description?: string;
}

/** 未登录引导卡片：跳转 SSO 登录或刷新登录状态 */
export function LoginRequired({
  title = '请先登录',
  description = '该应用已接入 Guard-Dog SSO 统一认证中心，登录后即可继续访问。',
}: LoginRequiredProps) {
  const { login, refresh } = useAuth();
  return (
    <StatusCard icon={<Lock className="h-6 w-6" />} title={title} description={description}>
      <Button className="w-full" icon={<LogIn className="h-4 w-4" />} onClick={login}>
        前往 SSO 统一认证登录
      </Button>
      <Button className="w-full" variant="outline" size="sm" icon={<RefreshCw className="h-3.5 w-3.5" />} onClick={() => void refresh()}>
        已完成登录？刷新状态
      </Button>
    </StatusCard>
  );
}

export interface RequireAuthProps extends LoginRequiredProps {
  children: ReactNode;
  /**
   * 身份接口不可达（非 401）时的处理：
   * - block（默认）：展示“服务暂不可用”并提供重试
   * - render：继续渲染 children，由应用自行降级（如离线演示数据）
   */
  onError?: 'block' | 'render';
  loadingText?: string;
}

/** 仅登录用户可见的内容；未登录展示 LoginRequired */
export function RequireAuth({ children, onError = 'block', loadingText, ...loginProps }: RequireAuthProps) {
  const { status, refresh } = useAuth();
  if (status === 'loading') return <PageLoading text={loadingText} />;
  if (status === 'anonymous') return <LoginRequired {...loginProps} />;
  if (status === 'error' && onError === 'block') {
    return (
      <StatusCard
        icon={<WifiOff className="h-6 w-6" />}
        title="服务暂不可用"
        description="暂时无法连接到后端服务，请稍后重试。"
      >
        <Button className="w-full" icon={<RefreshCw className="h-4 w-4" />} onClick={() => void refresh()}>
          重新连接
        </Button>
      </StatusCard>
    );
  }
  return <>{children}</>;
}

export interface RequireRoleProps extends RequireAuthProps {
  role: string;
}

/** 需要指定 SSO 角色的内容（如 admin 管理端） */
export function RequireRole({ role, children, ...rest }: RequireRoleProps) {
  const { hasRole } = useAuth();
  return (
    <RequireAuth {...rest}>
      {hasRole(role) ? (
        children
      ) : (
        <StatusCard
          icon={<ShieldAlert className="h-6 w-6" />}
          title="没有访问权限"
          description={`当前账号缺少「${role}」角色，请联系管理员在 SSO 中授权。`}
        />
      )}
    </RequireAuth>
  );
}
