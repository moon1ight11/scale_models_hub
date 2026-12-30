import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { catalogApi } from '../../api/catalog.js';

export function ModelRow({ model, showOwner = true }) {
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

    const displayName = model.marque ? `${model.marque.name} ${model.name}` : model.name;

    return (
        <Link to={`/models/${model.id}`} className="model-row">
            <div className="model-row__cover">
                {cover ? (
                    <img src={cover} alt={displayName} loading="lazy" />
                ) : (
                    <span className="muted">Нет фото</span>
                )}
            </div>

            <div className="model-row__main">
                <div className="model-row__title">{displayName}</div>
                <div className="model-row__sub">
                    {model.manufacturer?.name} · {model.category?.name} / {model.subcategory?.name}
                </div>
                {specs.length > 0 && <div className="model-row__specs">{specs.join(', ')}</div>}
            </div>

            <div className="model-row__aside">
                {model.scale?.value && (
                    <span
                        className="tag tag--red"
                        style={{
                            background: model.scale.color,
                            borderColor: model.scale.color,
                        }}
                    >
                        {model.scale.value}
                    </span>
                )}
                {showOwner && (
                    <div className="model-row__price-badge">
                        {model.owner?.city || model.owner?.username}
                    </div>
                )}
                <div className="model-row__place">
                    {new Date(model.created_at).toLocaleDateString()}
                </div>
            </div>
        </Link>
    );
}
