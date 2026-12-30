import { useQuery } from '@tanstack/react-query';
import { adminApi } from '../../api/admin.js';
import { StatsView } from '../stats/StatsView.jsx';

export function AdminStatsPage() {
    const { data, isLoading, isError, error } = useQuery({
        queryKey: ['admin-stats'],
        queryFn: adminApi.stats,
    });

    return (
        <div className="card">
            <h2 className="sub-title" style={{ marginTop: 0 }}>
                Общая статистика по приложению
            </h2>
            {isLoading && <div className="muted">Загрузка…</div>}
            {isError && <div className="banner error">{error.message}</div>}
            {data && <StatsView stats={data} totalUsers={data.total_users} showUsers />}
        </div>
    );
}
