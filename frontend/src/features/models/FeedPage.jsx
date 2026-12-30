import { useEffect, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useSearchParams } from 'react-router-dom';
import { modelsApi } from '../../api/models.js';
import { ModelCard } from './ModelCard.jsx';
import { ModelRow } from './ModelRow.jsx';
import { Filters } from './Filters.jsx';
import { Pagination } from '../../components/Pagination.jsx';

export function FeedPage() {
    const [sp, setSp] = useSearchParams();
    const [view, setView] = useState(sp.get('view') || 'grid');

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
        next.set('view', view);
        setSp(next, { replace: true });
    }, [filters, view, setSp]);

    const { data, isLoading, isError, error } = useQuery({
        queryKey: ['models', filters],
        queryFn: () => modelsApi.list(filters),
        placeholderData: (prev) => prev,
    });

    return (
        <div className="container">
            <h1 className="page-title">Коллекция моделей</h1>

            <Filters value={filters} onChange={setFilters} />

            <div className="feed-toolbar">
                <div className="feed-tabs">
                    <button className="feed-tab active">
                        {data?.total ?? 0} <span>моделей</span>
                    </button>
                </div>

                <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                    <div className="feed-sort">
                        <select
                            value={filters.sort}
                            onChange={(e) =>
                                setFilters((f) => ({ ...f, sort: e.target.value, page: 1 }))
                            }
                        >
                            <option value="created_at_desc">Сначала новые</option>
                            <option value="created_at_asc">Сначала старые</option>
                            <option value="name_asc">Название А→Я</option>
                            <option value="name_desc">Название Я→А</option>
                        </select>
                    </div>

                    <div className="feed-view">
                        <button
                            className={view === 'grid' ? 'active' : ''}
                            onClick={() => setView('grid')}
                        >
                            Плитка
                        </button>
                        <button
                            className={view === 'list' ? 'active' : ''}
                            onClick={() => setView('list')}
                        >
                            Список
                        </button>
                    </div>
                </div>
            </div>

            {isLoading && <div className="muted">Загрузка…</div>}
            {isError && <div className="banner error">{error.message}</div>}

            {data && data.items.length === 0 && (
                <div className="card muted">Моделей не найдено</div>
            )}

            {data && data.items.length > 0 && (
                <>
                    {view === 'grid' ? (
                        <div className="model-grid">
                            {data.items.map((m) => (
                                <ModelCard key={m.id} model={m} />
                            ))}
                        </div>
                    ) : (
                        <div className="model-list">
                            {data.items.map((m) => (
                                <ModelRow key={m.id} model={m} />
                            ))}
                        </div>
                    )}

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
