import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { catalogApi } from '../../api/catalog.js';

export function ModelCard({ model, showOwner = true }) {
    const cover = model.images?.[0]?.file_path;

    const { data: paramDefs } = useQuery({
        queryKey: ['parameters', model.subcategory?.id],
        queryFn: () => catalogApi.parameters(model.subcategory.id),
        enabled: !!model.subcategory?.id,
        staleTime: 5 * 60_000,
    });

    const requiredDefs = (paramDefs?.items || [])
        .filter((p) => p.is_required)
        .sort((a, b) => (a.sort_order || 0) - (b.sort_order || 0))
        .slice(0, 2);

    const paramValues = requiredDefs
        .map((p) => {
            const raw = model.parameters?.[String(p.id)];
            if (raw === undefined || raw === null || raw === '') return null;
            return { id: p.id, name: p.name, unit: p.unit, value: String(raw) };
        })
        .filter(Boolean);

    const badge = model.scale?.value || null;
    const displayName = model.marque ? `${model.marque.name} ${model.name}` : model.name;

    return (
        <Link to={`/models/${model.id}`} className="model-card">
            <div className="model-card__cover">
                {cover ? (
                    <img src={cover} alt={displayName} loading="lazy" />
                ) : (
                    <span
                        className="muted"
                        style={{
                            position: 'absolute',
                            inset: 0,
                            display: 'grid',
                            placeItems: 'center',
                            fontSize: 12,
                        }}
                    >
                        Нет фото
                    </span>
                )}
                {badge && (
                    <span className="model-card__badge" style={{ background: model.scale?.color }}>
                        {badge}
                    </span>
                )}
            </div>

            <div className="model-card__body">
                <div className="model-card__title" title={displayName}>
                    {displayName}
                </div>
                <div className="model-card__meta">
                    <span>{model.manufacturer?.name}</span>
                    <span className="sep">·</span>
                    <span>{model.category?.name}</span>
                </div>

                {paramValues.length > 0 && (
                    <div className="model-card__params">
                        {paramValues.map((p) => (
                            <span className="chip" key={p.id}>
                                {p.value}
                                {p.unit ? ` ${p.unit}` : ''}
                            </span>
                        ))}
                    </div>
                )}

                {showOwner && (
                    <div className="model-card__owner">
                        {model.owner?.username}
                        {model.owner?.city ? `, ${model.owner.city}` : ''}
                    </div>
                )}
            </div>
        </Link>
    );
}
