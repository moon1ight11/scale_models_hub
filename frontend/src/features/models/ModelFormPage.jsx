import { useEffect } from 'react';
import { useForm, useWatch } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useQuery, useQueryClient, useMutation } from '@tanstack/react-query';
import { useNavigate, useParams } from 'react-router-dom';
import { modelsApi } from '../../api/models.js';
import { catalogApi } from '../../api/catalog.js';
import { DynamicParamsFields } from './DynamicParamsFields.jsx';
import { ImageUploader } from './ImageUploader.jsx';

const schema = z.object({
    name: z.string().min(1, 'Введите название'),
    description: z.string().optional(),
    category_id: z.string().min(1, 'Выберите категорию'),
    subcategory_id: z.string().min(1, 'Выберите подкатегорию'),
    manufacturer_id: z.string().min(1, 'Выберите производителя'),
    marque_id: z.string().optional(),
    scale_id: z.string().min(1, 'Выберите масштаб'),
    parameters: z.record(z.any()).optional(),
});

export function ModelFormPage({ mode }) {
    const { id } = useParams();
    const nav = useNavigate();
    const qc = useQueryClient();
    const isEdit = mode === 'edit';

    const { data: existing, isLoading: loadingModel } = useQuery({
        queryKey: ['model', id],
        queryFn: () => modelsApi.get(id),
        enabled: isEdit,
    });

    const {
        register,
        handleSubmit,
        control,
        reset,
        watch,
        setError,
        formState: { errors, isSubmitting },
    } = useForm({
        resolver: zodResolver(schema),
        defaultValues: {
            name: '',
            description: '',
            category_id: '',
            subcategory_id: '',
            manufacturer_id: '',
            marque_id: '',
            scale_id: '',
            parameters: {},
        },
    });

    const categoryId = useWatch({ control, name: 'category_id' });
    const subcategoryId = useWatch({ control, name: 'subcategory_id' });
    const marqueId = useWatch({ control, name: 'marque_id' });

    const { data: cats } = useQuery({
        queryKey: ['categories'],
        queryFn: catalogApi.categories,
        staleTime: 5 * 60_000,
    });
    const { data: subs } = useQuery({
        queryKey: ['subcategories', categoryId],
        queryFn: () => catalogApi.subcategories(categoryId),
        enabled: !!categoryId,
    });
    const { data: manufacturers } = useQuery({
        queryKey: ['manufacturers', categoryId],
        queryFn: () => catalogApi.manufacturers(categoryId),
        enabled: !!categoryId,
    });
    const { data: marques } = useQuery({
        queryKey: ['marques', categoryId],
        queryFn: () => catalogApi.marques(categoryId),
        enabled: !!categoryId,
    });
    const { data: scales } = useQuery({
        queryKey: ['scales'],
        queryFn: catalogApi.scales,
        staleTime: 5 * 60_000,
    });
    const { data: paramDefs } = useQuery({
        queryKey: ['parameters', subcategoryId ? String(subcategoryId) : null],
        queryFn: () => catalogApi.parameters(subcategoryId),
        enabled: !!subcategoryId,
        staleTime: 5 * 60_000,
    });

    useEffect(() => {
        if (isEdit && existing) {
            reset({
                name: existing.name || '',
                description: existing.description || '',
                category_id: existing.category?.id || '',
                subcategory_id: existing.subcategory?.id || '',
                manufacturer_id: existing.manufacturer?.id || '',
                marque_id: existing.marque?.id || '',
                scale_id: existing.scale?.id || '',
                parameters: existing.parameters || {},
            });
        }
    }, [isEdit, existing, reset]);

    const createMut = useMutation({
        mutationFn: (payload) => modelsApi.create(payload),
        onSuccess: (created) => {
            qc.invalidateQueries({ queryKey: ['models'] });
            nav(`/models/${created.id}`, { replace: true });
        },
    });
    const updateMut = useMutation({
        mutationFn: (payload) => modelsApi.update(id, payload),
        onSuccess: () => {
            qc.invalidateQueries({ queryKey: ['model', id] });
            qc.invalidateQueries({ queryKey: ['models'] });
            nav(`/models/${id}`, { replace: true });
        },
    });

    const onSubmit = async (values) => {
        const defs = paramDefs?.items || [];
        const missing = defs.filter((p) => {
            if (!p.is_required) return false;
            const v = values.parameters?.[String(p.id)];
            return (
                v === '' ||
                v === null ||
                v === undefined ||
                (typeof v === 'number' && Number.isNaN(v))
            );
        });
        if (missing.length) {
            setError('parameters', {
                type: 'manual',
                message: `Заполните обязательные параметры: ${missing.map((p) => p.name).join(', ')}`,
            });
            return;
        }

        const defsById = Object.fromEntries(defs.map((p) => [String(p.id), p]));

        const cleanParams = {};
        for (const [k, v] of Object.entries(values.parameters || {})) {
            if (v === '' || v === null || v === undefined) continue;
            if (typeof v === 'number' && Number.isNaN(v)) continue;

            const def = defsById[k];
            if (def?.type === 'number') {
                const n = typeof v === 'number' ? v : Number(v);
                if (!Number.isNaN(n)) cleanParams[k] = n;
            } else {
                cleanParams[k] = v;
            }
        }

        const payload = {
            name: values.name,
            description: values.description || '',
            category_id: values.category_id,
            subcategory_id: values.subcategory_id,
            manufacturer_id: values.manufacturer_id,
            marque_id: values.marque_id || null,
            scale_id: values.scale_id,
            parameters: cleanParams,
        };

        if (isEdit) await updateMut.mutateAsync(payload);
        else await createMut.mutateAsync(payload);
    };

    if (isEdit && loadingModel) return <div className="container muted">Загрузка…</div>;

    const nameLabel = marqueId ? 'Модель *' : 'Название *';

    return (
        <div className="container">
            <h1 className="page-title">{isEdit ? 'Редактирование модели' : 'Новая модель'}</h1>
            <form className="card form-grid" onSubmit={handleSubmit(onSubmit)} noValidate>
                <div className="field">
                    <label>{nameLabel}</label>
                    <input className="input" {...register('name')} aria-invalid={!!errors.name} />
                    {errors.name && <span className="error-text">{errors.name.message}</span>}
                </div>

                <div className="field">
                    <label>Описание</label>
                    <textarea className="input" rows={3} {...register('description')} />
                </div>

                <div className="form-row">
                    <div className="field">
                        <label>Категория *</label>
                        <select
                            className="input"
                            {...register('category_id')}
                            aria-invalid={!!errors.category_id}
                        >
                            <option value="">—</option>
                            {cats?.items?.map((c) => (
                                <option key={c.id} value={c.id}>
                                    {c.name}
                                </option>
                            ))}
                        </select>
                        {errors.category_id && (
                            <span className="error-text">{errors.category_id.message}</span>
                        )}
                    </div>

                    <div className="field">
                        <label>Подкатегория *</label>
                        <select
                            className="input"
                            {...register('subcategory_id')}
                            disabled={!categoryId}
                            aria-invalid={!!errors.subcategory_id}
                        >
                            <option value="">—</option>
                            {subs?.items?.map((s) => (
                                <option key={s.id} value={s.id}>
                                    {s.name}
                                </option>
                            ))}
                        </select>
                        {errors.subcategory_id && (
                            <span className="error-text">{errors.subcategory_id.message}</span>
                        )}
                    </div>
                </div>

                <div className="form-row">
                    <div className="field">
                        <label>Производитель *</label>
                        <select
                            className="input"
                            {...register('manufacturer_id')}
                            disabled={!categoryId}
                            aria-invalid={!!errors.manufacturer_id}
                        >
                            <option value="">—</option>
                            {manufacturers?.items?.map((b) => (
                                <option key={b.id} value={b.id}>
                                    {b.name}
                                </option>
                            ))}
                        </select>
                        {errors.manufacturer_id && (
                            <span className="error-text">{errors.manufacturer_id.message}</span>
                        )}
                    </div>

                    <div className="field">
                        <label>Марка (необязательно)</label>
                        <select className="input" {...register('marque_id')} disabled={!categoryId}>
                            <option value="">—</option>
                            {marques?.items?.map((m) => (
                                <option key={m.id} value={m.id}>
                                    {m.name}
                                </option>
                            ))}
                        </select>
                    </div>
                </div>

                <div className="form-row">
                    <div className="field">
                        <label>Масштаб *</label>
                        <select
                            className="input"
                            {...register('scale_id')}
                            aria-invalid={!!errors.scale_id}
                        >
                            <option value="">—</option>
                            {scales?.items?.map((s) => (
                                <option key={s.id} value={s.id}>
                                    {s.value}
                                </option>
                            ))}
                        </select>
                        {errors.scale_id && (
                            <span className="error-text">{errors.scale_id.message}</span>
                        )}
                    </div>
                </div>

                <div className="form-section">
                    <h2 className="sub-title">Параметры подкатегории</h2>
                    {errors.parameters?.message && (
                        <div className="banner error">{errors.parameters.message}</div>
                    )}
                    <DynamicParamsFields
                        subcategoryId={subcategoryId || null}
                        register={register}
                        errors={errors}
                        watch={watch}
                    />
                </div>

                <div className="form-actions">
                    <button className="btn" type="submit" disabled={isSubmitting}>
                        {isSubmitting ? 'Сохраняем…' : isEdit ? 'Сохранить' : 'Создать'}
                    </button>
                    <button className="btn ghost" type="button" onClick={() => nav(-1)}>
                        Отмена
                    </button>
                </div>
            </form>

            {isEdit && existing && (
                <div className="card" style={{ marginTop: 20 }}>
                    <h2 className="sub-title">Фото</h2>
                    <ImageUploader
                        modelId={existing.id}
                        existingCount={existing.images?.length || 0}
                    />
                </div>
            )}
        </div>
    );
}
