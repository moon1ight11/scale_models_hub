import { NavLink, Outlet } from 'react-router-dom';

const tabs = [
    { to: 'stats', label: 'Статистика' },
    { to: 'categories', label: 'Категории' },
    { to: 'subcategories', label: 'Подкатегории' },
    { to: 'manufacturers', label: 'Производители' },
    { to: 'marques', label: 'Марки' },
    { to: 'parameters', label: 'Параметры' },
    { to: 'scales', label: 'Масштабы' },
];

export function AdminLayout() {
    return (
        <div className="container">
            <h1 className="page-title">Админка</h1>
            <div className="tabs">
                {tabs.map((t) => (
                    <NavLink
                        key={t.to}
                        to={t.to}
                        className={({ isActive }) => 'tab' + (isActive ? ' active' : '')}
                    >
                        {t.label}
                    </NavLink>
                ))}
            </div>
            <Outlet />
        </div>
    );
}
