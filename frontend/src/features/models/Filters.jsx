import { useQuery } from '@tanstack/react-query';
import { catalogApi } from '../../api/catalog.js';

function nameById(list, id, key = 'name') {
    if (id === undefined || id === null || id === '') return null;
    const item = (list?.items || []).find((x) => String(x.id) === String(id));
    return item ? item[key] : null;
}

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
    const { data: manufacturers } = useQuery({
        queryKey: ['manufacturers', value.category_id],
        queryFn: () => catalogApi.manufacturers(value.category_id),
        enabled: !!value.category_id,
        staleTime: 5 * 60_000,
    });
    const { data: marques } = useQuery({
        queryKey: ['marques', value.category_id],
        queryFn: () => catalogApi.marques(value.category_id),
        enabled: !!value.category_id,
        staleTime: 5 * 60_000,
    });
    const { data: scales } = useQuery({
        queryKey: ['scales'],
        queryFn: catalogApi.scales,
        staleTime: 5 * 60_000,
    });

    const set = (patch) => onChange({ ...value, ...patch, page: 1 });

    const active = [];
    if (value.search) {
        active.push({ key: 'search', label: `Поиск: «${value.search}»`, clear: { search: '' } });
    }
    if (value.category_id) {
        active.push({
            key: 'category_id',
            label: `Категория: ${nameById(cats, value.category_id) || '…'}`,
            clear: {
                category_id: undefined,
                subcategory_id: undefined,
                manufacturer_id: undefined,
                marque_id: undefined,
            },
        });
    }
    if (value.subcategory_id) {
        active.push({
            key: 'subcategory_id',
            label: `Подкатегория: ${nameById(subs, value.subcategory_id) || '…'}`,
            clear: { subcategory_id: undefined },
        });
    }
    if (value.manufacturer_id) {
        active.push({
            key: 'manufacturer_id',
            label: `Производитель: ${nameById(manufacturers, value.manufacturer_id) || '…'}`,
            clear: { manufacturer_id: undefined },
        });
    }
    if (value.marque_id) {
        active.push({
            key: 'marque_id',
            label: `Марка: ${nameById(marques, value.marque_id) || '…'}`,
            clear: { marque_id: undefined },
        });
    }
    if (value.scale_id) {
        active.push({
            key: 'scale_id',
            label: `Масштаб: ${nameById(scales, value.scale_id, 'value') || '…'}`,
            clear: { scale_id: undefined },
        });
    }

    const resetAll = () =>
        set({
            search: '',
            category_id: undefined,
            subcategory_id: undefined,
            manufacturer_id: undefined,
            marque_id: undefined,
            scale_id: undefined,
        });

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
                    className={'input' + (value.category_id ? ' input--active' : '')}
                    value={value.category_id || ''}
                    onChange={(e) =>
                        set({
                            category_id: e.target.value || undefined,
                            subcategory_id: undefined,
                            manufacturer_id: undefined,
                            marque_id: undefined,
                        })
                    }
                >
                    <option value="">Категория</option>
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
                    className={'input' + (value.subcategory_id ? ' input--active' : '')}
                    disabled={!value.category_id}
                    value={value.subcategory_id || ''}
                    onChange={(e) => set({ subcategory_id: e.target.value || undefined })}
                >
                    <option value="">Подкатегория</option>
                    {subs?.items?.map((s) => (
                        <option key={s.id} value={s.id}>
                            {s.name}
                        </option>
                    ))}
                </select>
            </div>

            <div className="field">
                <label>Производитель</label>
                <select
                    className={'input' + (value.manufacturer_id ? ' input--active' : '')}
                    disabled={!value.category_id}
                    value={value.manufacturer_id || ''}
                    onChange={(e) => set({ manufacturer_id: e.target.value || undefined })}
                >
                    <option value="">Производитель</option>
                    {manufacturers?.items?.map((b) => (
                        <option key={b.id} value={b.id}>
                            {b.name}
                        </option>
                    ))}
                </select>
            </div>

            <div className="field">
                <label>Марка</label>
                <select
                    className={'input' + (value.marque_id ? ' input--active' : '')}
                    disabled={!value.category_id}
                    value={value.marque_id || ''}
                    onChange={(e) => set({ marque_id: e.target.value || undefined })}
                >
                    <option value="">Марка</option>
                    {marques?.items?.map((m) => (
                        <option key={m.id} value={m.id}>
                            {m.name}
                        </option>
                    ))}
                </select>
            </div>

            <div className="field">
                <label>Масштаб</label>
                <select
                    className={'input' + (value.scale_id ? ' input--active' : '')}
                    value={value.scale_id || ''}
                    onChange={(e) => set({ scale_id: e.target.value || undefined })}
                >
                    <option value="">Масштаб</option>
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

            {active.length > 0 && (
                <div className="filters-active">
                    <span className="filters-active__label">Фильтр:</span>
                    {active.map((f) => (
                        <button
                            key={f.key}
                            type="button"
                            className="filter-chip"
                            title="Убрать фильтр"
                            onClick={() => set(f.clear)}
                        >
                            {f.label}
                            <span className="filter-chip__x" aria-hidden="true">
                                ×
                            </span>
                        </button>
                    ))}
                    <button type="button" className="btn ghost filter-chip__reset" onClick={resetAll}>
                        Сбросить всё
                    </button>
                </div>
            )}
        </div>
    );
}
