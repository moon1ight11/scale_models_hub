import { useState } from 'react';
import { useQuery, useQueryClient, useMutation } from '@tanstack/react-query';
import { catalogApi } from '../../api/catalog.js';
import { adminApi } from '../../api/admin.js';
import { AdminTable } from './AdminTable.jsx';

export function AdminBrandsPage() {
    const qc = useQueryClient();
    const { data: cats } = useQuery({
        queryKey: ['categories'],
        queryFn: catalogApi.categories,
        staleTime: 0,
    });
    const [categoryId, setCategoryId] = useState('');

    const { data, isLoading, isError, error } = useQuery({
        queryKey: ['brands', categoryId],
        queryFn: () => catalogApi.brands(categoryId),
        enabled: !!categoryId,
        staleTime: 0,
    });

    const invalidate = () => {
        qc.invalidateQueries({ queryKey: ['brands', categoryId] });
        qc.invalidateQueries({ queryKey: ['brands'] });
    };

    const createMut = useMutation({
        mutationFn: (p) => adminApi.brands.create(p),
        onSuccess: invalidate,
    });
    const updateMut = useMutation({
        mutationFn: ({ id, p }) => adminApi.brands.update(id, p),
        onSuccess: invalidate,
    });
    const removeMut = useMutation({
        mutationFn: (id) => adminApi.brands.remove(id),
        onSuccess: invalidate,
    });

    const fields = [
        { name: 'name', label: 'Название', required: true },
        { name: 'country', label: 'Страна' },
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
                <div className="card muted">Выберите категорию, чтобы увидеть марки</div>
            ) : (
                <AdminTable
                    title="Марки"
                    rows={data?.items}
                    isLoading={isLoading}
                    error={isError ? error : null}
                    columns={[
                        { key: 'name', label: 'Название' },
                        { key: 'country', label: 'Страна' },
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
