import { useQuery } from '@tanstack/react-query';
import { catalogApi } from '../../api/catalog.js';

export function Filters({ value, onChange }) {
    const { data: cats } = useQuery({
        queryKey: ['categories'],
        queryFn: catalogApi.categories,
        staleTime: 5 * 60_000,
    });
    const { data: subs } = useQuery({
        queryKey: ['subcategories', value.category_id],
        queryFn: () => catalogApi.subcategories(value.category_id),
        enabled: !!value.category_id,
        staleTime: 5 * 60_000,
    });
    const { data: brands } = useQuery({
        queryKey: ['brands', value.category_id],
        queryFn: () => catalogApi.brands(value.category_id),
        enabled: !!value.category_id,
        staleTime: 5 * 60_000,
    });
    const { data: scales } = useQuery({
        queryKey: ['scales'],
        queryFn: catalogApi.scales,
        staleTime: 5 * 60_000,
    });

    const set = (patch) => onChange({ ...value, ...patch, page: 1 });

    return (
        <div className="filters card">
            <div className="field filters__search">
                <input
                    className="input"
                    placeholder="Поиск по названию…"
                    value={value.search || ''}
                    onChange={(e) => set({ search: e.target.value })}
                />
            </div>

            <div className="field">
                <label>Категория</label>
                <select
                    className="input"
                    value={value.category_id || ''}
                    onChange={(e) =>
                        set({
                            category_id: e.target.value || undefined,
                            subcategory_id: undefined,
                            brand_id: undefined,
                        })
                    }
                >
                    <option value="">Все</option>
                    {cats?.items?.map((c) => (
                        <option key={c.id} value={c.id}>
                            {c.name}
                        </option>
                    ))}
                </select>
            </div>

            <div className="field">
                <label>Подкатегория</label>
                <select
                    className="input"
                    disabled={!value.category_id}
                    value={value.subcategory_id || ''}
                    onChange={(e) => set({ subcategory_id: e.target.value || undefined })}
                >
                    <option value="">Все</option>
                    {subs?.items?.map((s) => (
                        <option key={s.id} value={s.id}>
                            {s.name}
                        </option>
                    ))}
                </select>
            </div>

            <div className="field">
                <label>Марка</label>
                <select
                    className="input"
                    disabled={!value.category_id}
                    value={value.brand_id || ''}
                    onChange={(e) => set({ brand_id: e.target.value || undefined })}
                >
                    <option value="">Все</option>
                    {brands?.items?.map((b) => (
                        <option key={b.id} value={b.id}>
                            {b.name}
                        </option>
                    ))}
                </select>
            </div>

            <div className="field">
                <label>Масштаб</label>
                <select
                    className="input"
                    value={value.scale_id || ''}
                    onChange={(e) => set({ scale_id: e.target.value || undefined })}
                >
                    <option value="">Все</option>
                    {scales?.items?.map((s) => (
                        <option key={s.id} value={s.id}>
                            {s.value}
                        </option>
                    ))}
                </select>
            </div>

            <div className="field">
                <label>Сортировка</label>
                <select
                    className="input"
                    value={value.sort || 'created_at_desc'}
                    onChange={(e) => set({ sort: e.target.value })}
                >
                    <option value="created_at_desc">Сначала новые</option>
                    <option value="created_at_asc">Сначала старые</option>
                    <option value="name_asc">Название А→Я</option>
                    <option value="name_desc">Название Я→А</option>
                </select>
            </div>
        </div>
    );
}
