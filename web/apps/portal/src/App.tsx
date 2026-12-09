import { BrowserRouter, Navigate, Outlet, Route, Routes } from 'react-router-dom';
import { LayoutGrid } from 'lucide-react';
import { AuthProvider, RequireRole } from '@website/auth';
import { SiteFooter, ToastProvider } from '@website/ui';
import { ME_URL } from './api/client';
import { ADMIN_ROLE, PortalHeader } from './components/PortalHeader';
import { AdminAppsPage } from './pages/AdminAppsPage';
import { HomePage } from './pages/HomePage';

function Layout() {
  return (
    <div className="paper-grain flex min-h-screen flex-col">
      <PortalHeader />
      <main className="mx-auto w-full max-w-7xl flex-1 px-4 py-8 sm:px-6 lg:px-8">
        <Outlet />
      </main>
      <SiteFooter>
        <LayoutGrid className="h-3.5 w-3.5 text-[#C85A32]" />
        <span>应用中心 · 统一入口</span>
      </SiteFooter>
    </div>
  );
}

export function App() {
  return (
    <ToastProvider>
      <AuthProvider meUrl={ME_URL}>
        <BrowserRouter basename={import.meta.env.BASE_URL}>
          <Routes>
            <Route element={<Layout />}>
              <Route index element={<HomePage />} />
              <Route
                path="admin"
                element={
                  <RequireRole role={ADMIN_ROLE} title="请先登录管理员账号" description="入口管理仅对拥有 admin 角色的账号开放。">
                    <AdminAppsPage />
                  </RequireRole>
                }
              />
              <Route path="*" element={<Navigate to="/" replace />} />
            </Route>
          </Routes>
        </BrowserRouter>
      </AuthProvider>
    </ToastProvider>
  );
}
