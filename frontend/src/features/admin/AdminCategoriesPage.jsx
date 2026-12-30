import { useQuery, useQueryClient, useMutation } from '@tanstack/react-query';
import { catalogApi } from '../../api/catalog.js';
import { adminApi } from '../../api/admin.js';
import { AdminTable } from './AdminTable.jsx';

export function AdminCategoriesPage() {
    const qc = useQueryClient();
    const { data, isLoading, isError, error } = useQuery({
        queryKey: ['categories'],
        queryFn: catalogApi.categories,
        staleTime: 0,
    });

    const createMut = useMutation({
        mutationFn: (p) => adminApi.categories.create(p),
        onSuccess: () => qc.invalidateQueries({ queryKey: ['categories'] }),
    });
    const updateMut = useMutation({
        mutationFn: ({ id, p }) => adminApi.categories.update(id, p),
        onSuccess: () => qc.invalidateQueries({ queryKey: ['categories'] }),
    });
    const removeMut = useMutation({
        mutationFn: (id) => adminApi.categories.remove(id),
        onSuccess: () => qc.invalidateQueries({ queryKey: ['categories'] }),
    });

    return (
        <AdminTable
            title="Категории"
            rows={data?.items}
            isLoading={isLoading}
            error={isError ? error : null}
            columns={[
                { key: 'name', label: 'Название' },
                { key: 'slug', label: 'Slug' },
            ]}
            fields={[
                { name: 'name', label: 'Название', required: true },
                { name: 'slug', label: 'Slug', required: true },
            ]}
            onCreate={createMut.mutateAsync}
            onUpdate={(id, p) => updateMut.mutateAsync({ id, p })}
            onRemove={(id) => removeMut.mutateAsync(id)}
            isSaving={createMut.isPending || updateMut.isPending}
            titleKey="name"
        />
    );
}
