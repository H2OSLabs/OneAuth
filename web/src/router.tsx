import { createBrowserRouter, Navigate } from 'react-router-dom';
import { ProtectedRoute } from './components/ProtectedRoute';
import LoginPage from './pages/Login';
import RegisterPage from './pages/Register';
import RecoveryPage from './pages/Recovery';
import SettingsPage from './pages/Settings';
import HomePage from './pages/Home';
import ProfilePage from './pages/Profile';
import ConsentPage from './pages/Consent';
import LogoutPage from './pages/Logout';
import PopupTestPage from './pages/PopupTest';

// Admin pages
import AdminLayout from './pages/Admin';
import DashboardPage from './pages/Admin/Dashboard';
import UsersPage from './pages/Admin/Users';
import UserDetailPage from './pages/Admin/Users/UserDetail';
import ClientsPage from './pages/Admin/Clients';
import ClientDetailPage from './pages/Admin/Clients/ClientDetail';
import ScopesPage from './pages/Admin/Scopes';
import ProvidersPage from './pages/Admin/Providers';
import AuditLogsPage from './pages/Admin/AuditLogs';
import LockoutPage from './pages/Admin/Lockout';
import RolesPage from './pages/Admin/Roles';
import RateLimitPage from './pages/Admin/RateLimit';
import SystemPage from './pages/Admin/System';

export const router = createBrowserRouter([
  {
    path: '/',
    element: (
      <ProtectedRoute>
        <HomePage />
      </ProtectedRoute>
    ),
  },
  {
    path: '/login',
    element: <LoginPage />,
  },
  {
    path: '/consent',
    element: <ConsentPage />,
  },
  {
    path: '/logout',
    element: <LogoutPage />,
  },
  {
    path: '/register',
    element: <RegisterPage />,
  },
  {
    path: '/recovery',
    element: <RecoveryPage />,
  },
  {
    path: '/settings',
    element: (
      <ProtectedRoute>
        <SettingsPage />
      </ProtectedRoute>
    ),
  },
  {
    path: '/profile',
    element: (
      <ProtectedRoute>
        <ProfilePage />
      </ProtectedRoute>
    ),
  },
  {
    path: '/popup-test',
    element: <PopupTestPage />,
  },
  // Admin routes
  {
    path: '/admin',
    element: <AdminLayout />,
    children: [
      {
        index: true,
        element: <DashboardPage />,
      },
      {
        path: 'users',
        element: <UsersPage />,
      },
      {
        path: 'users/:id',
        element: <UserDetailPage />,
      },
      {
        path: 'clients',
        element: <ClientsPage />,
      },
      {
        path: 'clients/:id',
        element: <ClientDetailPage />,
      },
      {
        path: 'scopes',
        element: <ScopesPage />,
      },
      {
        path: 'providers',
        element: <ProvidersPage />,
      },
      {
        path: 'audit-logs',
        element: <AuditLogsPage />,
      },
      {
        path: 'lockout',
        element: <LockoutPage />,
      },
      {
        path: 'roles',
        element: <RolesPage />,
      },
      {
        path: 'rate-limit',
        element: <RateLimitPage />,
      },
      {
        path: 'system',
        element: <SystemPage />,
      },
    ],
  },
  {
    path: '*',
    element: <Navigate to="/" replace />,
  },
]);
