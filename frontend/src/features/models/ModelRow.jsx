import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { catalogApi } from '../../api/catalog.js';

export function ModelRow({ model }) {
    const cover = model.images?.[0]?.file_path;

    const { data: paramDefs } = useQuery({
        queryKey: ['parameters', model.subcategory?.id],
        queryFn: () => catalogApi.parameters(model.subcategory.id),
        enabled: !!model.subcategory?.id,
        staleTime: 5 * 60_000,
    });

    const specs = (paramDefs?.items || [])
        .filter((p) => p.is_required)
        .sort((a, b) => (a.sort_order || 0) - (b.sort_order || 0))
        .map((p) => {
            const raw = model.parameters?.[String(p.id)];
            if (raw === undefined || raw === null || raw === '') return null;
            return `${p.name}: ${raw}${p.unit ? ` ${p.unit}` : ''}`;
        })
        .filter(Boolean);

    return (
        <Link to={`/models/${model.id}`} className="model-row">
            <div className="model-row__cover">
                {cover ? (
                    <img src={cover} alt={model.name} loading="lazy" />
                ) : (
                    <span className="muted">Нет фото</span>
                )}
            </div>

            <div className="model-row__main">
                <div className="model-row__title">
                    <span className="model-row__dot">↑</span>
                    {model.name}
                </div>
                <div className="model-row__sub">
                    {model.brand?.name} · {model.category?.name} / {model.subcategory?.name}
                </div>
                {specs.length > 0 && <div className="model-row__specs">{specs.join(', ')}</div>}
                <div className="model-row__tags">
                    {model.scale?.value && (
                        <span className="tag tag--red">{model.scale.value}</span>
                    )}
                    {model.brand?.country && <span className="tag">{model.brand.country}</span>}
                </div>
            </div>

            <div className="model-row__aside">
                <div className="model-row__price">#{model.id}</div>
                <div className="model-row__price-badge">
                    {model.owner?.city || model.owner?.username}
                </div>
                <div className="model-row__place">
                    {new Date(model.created_at).toLocaleDateString()}
                </div>
            </div>
        </Link>
    );
}
