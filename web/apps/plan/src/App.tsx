import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { AuthProvider } from '@website/auth';
import { ToastProvider } from '@website/ui';
import { ME_URL } from './api/client';
import { AppLayout } from './layout/AppLayout';
import { ExplorePage } from './pages/ExplorePage';
import { InsightsPage } from './pages/InsightsPage';
import { PlansPage } from './pages/PlansPage';
import { VisitedPage } from './pages/VisitedPage';
import { TravelDataProvider } from './state/TravelDataContext';

export function App() {
  return (
    <ToastProvider>
      <AuthProvider meUrl={ME_URL}>
        <TravelDataProvider>
          <BrowserRouter basename={import.meta.env.BASE_URL}>
            <Routes>
              <Route element={<AppLayout />}>
                <Route index element={<ExplorePage />} />
                <Route path="visited" element={<VisitedPage />} />
                <Route path="plans" element={<PlansPage />} />
                <Route path="insights" element={<InsightsPage />} />
                <Route path="*" element={<Navigate to="/" replace />} />
              </Route>
            </Routes>
          </BrowserRouter>
        </TravelDataProvider>
      </AuthProvider>
    </ToastProvider>
  );
}

export default App;
