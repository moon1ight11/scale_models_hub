import { NavLink, Outlet, useNavigate } from 'react-router-dom';
import { useAuth } from '../features/auth/AuthProvider.jsx';
import { isAdmin } from '../lib/roles.js';

export function Layout() {
    const { user, logout } = useAuth();
    const nav = useNavigate();

    const onLogout = async () => {
        await logout();
        nav('/login', { replace: true });
    };

    return (
        <div className="app-shell">
            <header className="header">
                <NavLink to="/" className="brand">
                    <img src="/logo.svg" alt="" className="brand-logo" />
                    ScaleModelsHub
                </NavLink>

                {user && (
                    <nav>
                        <NavLink to="/" end>
                            Лента
                        </NavLink>
                        <NavLink to="/garage">Мой гараж</NavLink>
                        <NavLink to="/profile">Профиль</NavLink>
                        {isAdmin(user) && <NavLink to="/admin">Админка</NavLink>}
                    </nav>
                )}

                <div className="spacer" />

                {user ? (
                    <>
                        <span className="muted">{user.username}</span>
                        <button className="btn ghost" onClick={onLogout}>
                            Выйти
                        </button>
                    </>
                ) : (
                    <>
                        <NavLink to="/login">Вход</NavLink>
                        <NavLink to="/register">Регистрация</NavLink>
                    </>
                )}
            </header>

            <Outlet />
        </div>
    );
}
