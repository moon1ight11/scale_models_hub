import { useState } from 'react';
import { useQuery, useQueryClient, useMutation } from '@tanstack/react-query';
import { catalogApi } from '../../api/catalog.js';
import { adminApi } from '../../api/admin.js';
import { AdminTable } from './AdminTable.jsx';

export function AdminParametersPage() {
    const qc = useQueryClient();
    const { data: cats } = useQuery({
        queryKey: ['categories'],
        queryFn: catalogApi.categories,
        staleTime: 0,
    });
    const [categoryId, setCategoryId] = useState('');
    const [subcategoryId, setSubcategoryId] = useState('');

    const { data: subs } = useQuery({
        queryKey: ['subcategories', categoryId],
        queryFn: () => catalogApi.subcategories(categoryId),
        enabled: !!categoryId,
    });

    const { data, isLoading, isError, error } = useQuery({
        queryKey: ['parameters', subcategoryId ? Number(subcategoryId) : null],
        queryFn: () => catalogApi.parameters(Number(subcategoryId)),
        enabled: !!subcategoryId,
        staleTime: 0,
    });

    const invalidate = () => {
        qc.invalidateQueries({ queryKey: ['parameters', Number(subcategoryId)] });
    };

    const createMut = useMutation({
        mutationFn: (p) => adminApi.parameters.create(p),
        onSuccess: invalidate,
    });
    const updateMut = useMutation({
        mutationFn: ({ id, p }) => adminApi.parameters.update(id, p),
        onSuccess: invalidate,
    });
    const removeMut = useMutation({
        mutationFn: (id) => adminApi.parameters.remove(id),
        onSuccess: invalidate,
    });

    const fields = [
        { name: 'name', label: 'Название', required: true },
        {
            name: 'subcategory_id',
            label: 'Подкатегория',
            type: 'select',
            required: true,
            options: (subs?.items || []).map((s) => ({ value: s.id, label: s.name })),
        },
        {
            name: 'type',
            label: 'Тип',
            type: 'select',
            required: true,
            options: [
                { value: 'string', label: 'string' },
                { value: 'number', label: 'number' },
                { value: 'enum', label: 'enum' },
            ],
        },
        { name: 'unit', label: 'Единица' },
        { name: 'options', label: 'Опции (через запятую, для enum)', type: 'array' },
        { name: 'sort_order', label: 'Порядок', type: 'number' },
        { name: 'is_filterable', label: 'Фильтруемый', type: 'checkbox' },
        { name: 'is_required', label: 'Обязательный', type: 'checkbox' },
    ];

    return (
        <>
            <div className="form-row" style={{ marginBottom: 12 }}>
                <div className="field">
                    <label>Категория</label>
                    <select
                        className="input"
                        value={categoryId}
                        onChange={(e) => {
                            setCategoryId(e.target.value);
                            setSubcategoryId('');
                        }}
                    >
                        <option value="">— выберите —</option>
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
                        disabled={!categoryId}
                        value={subcategoryId}
                        onChange={(e) => setSubcategoryId(e.target.value)}
                    >
                        <option value="">— выберите —</option>
                        {subs?.items?.map((s) => (
                            <option key={s.id} value={s.id}>
                                {s.name}
                            </option>
                        ))}
                    </select>
                </div>
            </div>

            {!subcategoryId ? (
                <div className="card muted">Выберите подкатегорию, чтобы увидеть параметры</div>
            ) : (
                <AdminTable
                    title="Параметры"
                    rows={data?.items}
                    isLoading={isLoading}
                    error={isError ? error : null}
                    columns={[
                        { key: 'name', label: 'Название' },
                        { key: 'type', label: 'Тип' },
                        { key: 'unit', label: 'Ед.' },
                        { key: 'sort_order', label: 'Порядок' },
                        { key: 'is_filterable', label: 'Фильтр' },
                        { key: 'is_required', label: 'Обязат.' },
                    ]}
                    fields={fields}
                    onCreate={createMut.mutateAsync}
                    onUpdate={(id, p) => updateMut.mutateAsync({ id, p })}
                    onRemove={(id) => removeMut.mutateAsync(id)}
                    isSaving={createMut.isPending || updateMut.isPending}
                    titleKey="name"
                />
            )}
        </>
    );
}
