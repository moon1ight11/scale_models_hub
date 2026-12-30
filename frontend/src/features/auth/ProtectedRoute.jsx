import { Navigate, useLocation } from 'react-router-dom';
import { useAuth } from './AuthProvider.jsx';
import { isAdmin } from '../../lib/roles.js';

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
    if (!isAdmin(user)) return <Navigate to="/" replace />;
    return children;
}
