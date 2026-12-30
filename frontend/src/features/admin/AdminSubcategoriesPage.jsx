import { useState } from 'react';
import { useQuery, useQueryClient, useMutation } from '@tanstack/react-query';
import { catalogApi } from '../../api/catalog.js';
import { adminApi } from '../../api/admin.js';
import { AdminTable } from './AdminTable.jsx';

export function AdminSubcategoriesPage() {
    const qc = useQueryClient();
    const { data: cats } = useQuery({
        queryKey: ['categories'],
        queryFn: catalogApi.categories,
        staleTime: 0,
    });
    const [categoryId, setCategoryId] = useState('');

    const { data, isLoading, isError, error } = useQuery({
        queryKey: ['subcategories', categoryId],
        queryFn: () => catalogApi.subcategories(categoryId),
        enabled: !!categoryId,
        staleTime: 0,
    });

    const invalidate = () => {
        qc.invalidateQueries({ queryKey: ['subcategories', categoryId] });
        qc.invalidateQueries({ queryKey: ['subcategories'] });
    };

    const createMut = useMutation({
        mutationFn: (p) => adminApi.subcategories.create(p),
        onSuccess: invalidate,
    });
    const updateMut = useMutation({
        mutationFn: ({ id, p }) => adminApi.subcategories.update(id, p),
        onSuccess: invalidate,
    });
    const removeMut = useMutation({
        mutationFn: (id) => adminApi.subcategories.remove(id),
        onSuccess: invalidate,
    });

    const fields = [
        { name: 'name', label: 'Название', required: true },
        { name: 'slug', label: 'Slug', required: true },
        {
            name: 'category_id',
            label: 'Категория',
            type: 'select',
            required: true,
            options: (cats?.items || []).map((c) => ({ value: c.id, label: c.name })),
        },
    ];

    return (
        <>
            <div className="field" style={{ maxWidth: 260, marginBottom: 12 }}>
                <label>Категория для фильтра</label>
                <select
                    className="input"
                    value={categoryId}
                    onChange={(e) => setCategoryId(e.target.value)}
                >
                    <option value="">— выберите —</option>
                    {cats?.items?.map((c) => (
                        <option key={c.id} value={c.id}>
                            {c.name}
                        </option>
                    ))}
                </select>
            </div>

            {!categoryId ? (
                <div className="card muted">Выберите категорию, чтобы увидеть подкатегории</div>
            ) : (
                <AdminTable
                    title="Подкатегории"
                    rows={data?.items}
                    isLoading={isLoading}
                    error={isError ? error : null}
                    columns={[
                        { key: 'name', label: 'Название' },
                        { key: 'slug', label: 'Slug' },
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
