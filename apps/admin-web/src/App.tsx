import type { ReactNode } from "react";
import { Navigate, Route, Routes } from "react-router-dom";
import { AppShell } from "./layouts/AppShell";
import { currentUser } from "./shared/auth/session";
import Login from "./pages/Login";
import DashboardPage from "./pages/Dashboard";
import SitesPage from "./pages/Sites";
import SiteDetailPage from "./pages/SiteDetail";
import EmployeesPage from "./pages/Employees";
import TemplatesPage from "./pages/Templates";
import PaymentsPage from "./pages/Payments";
import ReportsPage from "./pages/Reports";
import SettingsPage from "./pages/Settings";

function Guard({ children }: { children: ReactNode }) {
  if (!currentUser()) return <Navigate to="/login" replace />;
  return children;
}

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route
        path="/*"
        element={
          <Guard>
            <AppShell>
              <Routes>
                <Route path="/" element={<DashboardPage />} />
                <Route path="/sites" element={<SitesPage />} />
                <Route path="/sites/:id" element={<SiteDetailPage />} />
                <Route path="/employees" element={<EmployeesPage />} />
                <Route path="/templates" element={<TemplatesPage />} />
                <Route path="/payments" element={<PaymentsPage />} />
                <Route path="/reports" element={<ReportsPage />} />
                <Route path="/settings" element={<SettingsPage />} />
              </Routes>
            </AppShell>
          </Guard>
        }
      />
    </Routes>
  );
}
