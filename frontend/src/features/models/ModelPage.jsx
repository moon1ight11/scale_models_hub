import { useState } from 'react';
import { useQuery, useQueryClient, useMutation } from '@tanstack/react-query';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { modelsApi } from '../../api/models.js';
import { catalogApi } from '../../api/catalog.js';
import { ImageGallery } from './ImageGallery.jsx';
import { ImageUploader } from './ImageUploader.jsx';
import { useAuth } from '../auth/AuthProvider.jsx';

export function ModelPage() {
    const { id } = useParams();
    const nav = useNavigate();
    const qc = useQueryClient();
    const { user } = useAuth();
    const [showDetails, setShowDetails] = useState(false);

    const {
        data: model,
        isLoading,
        isError,
        error,
    } = useQuery({
        queryKey: ['model', id],
        queryFn: () => modelsApi.get(id),
    });

    const { data: params } = useQuery({
        queryKey: ['parameters', model?.subcategory?.id],
        queryFn: () => catalogApi.parameters(model.subcategory.id),
        enabled: !!model?.subcategory?.id,
        staleTime: 5 * 60_000,
    });

    const removeMut = useMutation({
        mutationFn: () => modelsApi.remove(id),
        onSuccess: () => {
            qc.invalidateQueries({ queryKey: ['models'] });
            nav('/', { replace: true });
        },
    });

    const removeImageMut = useMutation({
        mutationFn: (imageId) => modelsApi.removeImage(id, imageId),
        onSuccess: () => {
            qc.invalidateQueries({ queryKey: ['model', id] });
            qc.invalidateQueries({ queryKey: ['models'] });
        },
    });

    if (isLoading) return <div className="container muted">Загрузка…</div>;
    if (isError) {
        return (
            <div className="container">
                <div className="banner error">{error.message}</div>
            </div>
        );
    }
    if (!model) return null;

    const isOwner = user && model.owner?.id === user.id;
    const paramDefs = params?.items || [];
    const paramRows = paramDefs
        .map((p) => ({
            ...p,
            value: model.parameters?.[String(p.id)],
        }))
        .filter((p) => p.value != null && p.value !== '');
    const displayName = model.marque ? `${model.marque.name} ${model.name}` : model.name;

    return (
        <div className="container">
            <div className="model-page">
                <div className="model-page__media">
                    <ImageGallery
                        key={(model.images || []).map((i) => i.id).join(',')}
                        images={model.images}
                        canEdit={isOwner}
                        onRemove={(imageId) => {
                            if (confirm('Удалить фото?')) removeImageMut.mutate(imageId);
                        }}
                    />
                    {isOwner && (
                        <div style={{ marginTop: 12 }}>
                            <ImageUploader
                                modelId={model.id}
                                existingCount={model.images?.length || 0}
                            />
                        </div>
                    )}
                </div>

                <div className="model-page__info">
                    <h1 className="page-title">{displayName}</h1>

                    <div className="model-info-block">
                        <div className="kv">
                            <div>
                                <span className="muted">Масштаб</span>
                                <div>
                                    {model.scale?.value ? (
                                        <span
                                            className="tag tag--red"
                                            style={{
                                                background: model.scale.color,
                                                borderColor: model.scale.color,
                                            }}
                                        >
                                            {model.scale.value}
                                        </span>
                                    ) : (
                                        '—'
                                    )}
                                </div>
                            </div>
                            <div>
                                <span className="muted">Марка</span>
                                <div>{model.marque?.name || '—'}</div>
                            </div>
                            {paramRows.map((p) => (
                                <div key={p.id}>
                                    <span className="muted">
                                        {p.name}
                                        {p.unit ? `, ${p.unit}` : ''}
                                    </span>
                                    <div>{String(p.value)}</div>
                                </div>
                            ))}
                        </div>
                    </div>

                    {model.description && <p className="muted">{model.description}</p>}

                    <div className="model-details">
                        <button
                            className="btn ghost"
                            type="button"
                            onClick={() => setShowDetails((v) => !v)}
                        >
                            Информация о модели {showDetails ? '▲' : '▼'}
                        </button>

                        {showDetails && (
                            <div className="model-details__popover card">
                                <div className="kv">
                                    <div>
                                        <span className="muted">Категория</span>
                                        <div>{model.category?.name}</div>
                                    </div>
                                    <div>
                                        <span className="muted">Подкатегория</span>
                                        <div>{model.subcategory?.name}</div>
                                    </div>
                                    <div>
                                        <span className="muted">Производитель</span>
                                        <div>
                                            {model.manufacturer?.name}
                                            {model.manufacturer?.country
                                                ? ` (${model.manufacturer.country})`
                                                : ''}
                                        </div>
                                    </div>
                                    <div>
                                        <span className="muted">Владелец</span>
                                        <div>
                                            {model.owner?.username}
                                            {model.owner?.city ? `, ${model.owner.city}` : ''}
                                        </div>
                                    </div>
                                    <div>
                                        <span className="muted">Создано</span>
                                        <div>{new Date(model.created_at).toLocaleString()}</div>
                                    </div>
                                </div>
                            </div>
                        )}
                    </div>

                    {isOwner && (
                        <div className="model-page__actions">
                            <Link className="btn" to={`/models/${model.id}/edit`}>
                                Редактировать
                            </Link>
                            <button
                                className="btn ghost"
                                disabled={removeMut.isPending}
                                onClick={() => {
                                    if (confirm('Удалить модель и все её фото?'))
                                        removeMut.mutate();
                                }}
                            >
                                {removeMut.isPending ? 'Удаляем…' : 'Удалить'}
                            </button>
                        </div>
                    )}
                </div>
            </div>
        </div>
    );
}
