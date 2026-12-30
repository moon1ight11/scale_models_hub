import { Navigate, useLocation } from 'react-router-dom';
import { useAuth } from '../auth/AuthProvider.jsx';

export function ProtectedRoute({ children }) {
  const { isAuthenticated, isLoading } = useAuth();
  const loc = useLocation();

  if (isLoading) return <div className="container muted">Загрузка…</div>;
  if (!isAuthenticated) return <Navigate to="/login" replace state={{ from: loc }} />;
  return children;
}

export function AdminRoute({ children }) {
  const { user, isLoading } = useAuth();
  if (isLoading) return <div className="container muted">Загрузка…</div>;
  if (!user) return <Navigate to="/login" replace />;
  const isAdmin = user.is_admin === true || user.role === 'admin';
  if (!isAdmin) return <Navigate to="/" replace />;
  return children;
}