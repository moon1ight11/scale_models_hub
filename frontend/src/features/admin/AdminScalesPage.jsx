import { useQuery, useQueryClient, useMutation } from '@tanstack/react-query';
import { catalogApi } from '../../api/catalog.js';
import { adminApi } from '../../api/admin.js';
import { AdminTable } from './AdminTable.jsx';

export function AdminScalesPage() {
    const qc = useQueryClient();
    const { data, isLoading, isError, error } = useQuery({
        queryKey: ['scales'],
        queryFn: catalogApi.scales,
        staleTime: 0,
    });

    const createMut = useMutation({
        mutationFn: (p) => adminApi.scales.create(p),
        onSuccess: () => qc.invalidateQueries({ queryKey: ['scales'] }),
    });
    const updateMut = useMutation({
        mutationFn: ({ id, p }) => adminApi.scales.update(id, p),
        onSuccess: () => qc.invalidateQueries({ queryKey: ['scales'] }),
    });
    const removeMut = useMutation({
        mutationFn: (id) => adminApi.scales.remove(id),
        onSuccess: () => qc.invalidateQueries({ queryKey: ['scales'] }),
    });

    return (
        <AdminTable
            title="Масштабы (от большого к маленькому)"
            rows={data?.items}
            isLoading={isLoading}
            error={isError ? error : null}
            columns={[
                { key: 'value', label: 'Значение' },
                { key: 'color', label: 'Цвет' },
            ]}
            fields={[
                { name: 'value', label: 'Значение (напр. 1:24)', required: true },
                { name: 'color', label: 'Цвет', type: 'color' },
            ]}
            onCreate={createMut.mutateAsync}
            onUpdate={(id, p) => updateMut.mutateAsync({ id, p })}
            onRemove={(id) => removeMut.mutateAsync(id)}
            isSaving={createMut.isPending || updateMut.isPending}
            titleKey="value"
        />
    );
}
