import { useEffect, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link, useSearchParams } from 'react-router-dom';
import { apiFetch } from '../../api/client.js';
import { ModelCard } from './ModelCard.jsx';
import { Filters } from './Filters.jsx';
import { Pagination } from '../../components/Pagination.jsx';

export function MyGaragePage() {
    const [sp, setSp] = useSearchParams();
    const initial = {
        page: Number(sp.get('page') || 1),
        limit: Number(sp.get('limit') || 10),
        sort: sp.get('sort') || 'created_at_desc',
        category_id: sp.get('category_id') ? Number(sp.get('category_id')) : undefined,
        subcategory_id: sp.get('subcategory_id') ? Number(sp.get('subcategory_id')) : undefined,
        brand_id: sp.get('brand_id') ? Number(sp.get('brand_id')) : undefined,
        scale_id: sp.get('scale_id') ? Number(sp.get('scale_id')) : undefined,
        search: sp.get('search') || '',
    };
    const [filters, setFilters] = useState(initial);

    useEffect(() => {
        const next = new URLSearchParams();
        for (const [k, v] of Object.entries(filters)) {
            if (v !== undefined && v !== null && v !== '') next.set(k, String(v));
        }
        setSp(next, { replace: true });
    }, [filters, setSp]);

    const { data, isLoading, isError, error } = useQuery({
        queryKey: ['my-models', filters],
        queryFn: () => {
            const qs = new URLSearchParams();
            Object.entries(filters).forEach(([k, v]) => {
                if (v !== undefined && v !== null && v !== '') qs.set(k, v);
            });
            return apiFetch(`/users/me/models?${qs.toString()}`);
        },
        placeholderData: (prev) => prev,
    });

    return (
        <div className="container">
            <div className="page-head">
                <h1 className="page-title">Мой гараж</h1>
                <Link className="btn" to="/models/new">
                    Добавить модель
                </Link>
            </div>

            <Filters value={filters} onChange={setFilters} />

            {isLoading && <div className="muted">Загрузка…</div>}
            {isError && <div className="banner error">{error.message}</div>}
            {data && data.items.length === 0 && (
                <div className="card muted">У вас пока нет моделей</div>
            )}
            {data && data.items.length > 0 && (
                <>
                    <div className="model-grid">
                        {data.items.map((m) => (
                            <ModelCard key={m.id} model={m} />
                        ))}
                    </div>
                    <Pagination
                        page={filters.page}
                        limit={filters.limit}
                        total={data.total}
                        onPage={(p) => setFilters((f) => ({ ...f, page: p }))}
                    />
                </>
            )}
        </div>
    );
}
