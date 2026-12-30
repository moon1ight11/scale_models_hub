import { useQuery } from '@tanstack/react-query';
import { catalogApi } from '../../api/catalog.js';

export function DynamicParamsFields({ subcategoryId, register, errors, watch }) {
    const { data, isLoading } = useQuery({
        queryKey: ['parameters', subcategoryId],
        queryFn: () => catalogApi.parameters(subcategoryId),
        enabled: !!subcategoryId,
        staleTime: 5 * 60_000,
    });

    if (!subcategoryId) return <div className="muted">Сначала выберите подкатегорию</div>;
    if (isLoading) return <div className="muted">Загрузка параметров…</div>;

    const defs = data?.items || [];
    if (!defs.length) return <div className="muted">У подкатегории нет параметров</div>;

    const paramsObj = watch('parameters') || {};

    return (
        <div className="params-form">
            {defs.map((p) => {
                const key = String(p.id);
                const fieldName = `parameters.${key}`;
                const err = errors?.parameters?.[key];

                const baseRules = {
                    required: p.is_required ? 'Обязательное поле' : false,
                };

                if (p.type === 'enum' && Array.isArray(p.options)) {
                    return (
                        <div className="field" key={p.id}>
                            <label>
                                {p.name}
                                {p.unit ? ` (${p.unit})` : ''}
                                {p.is_required ? ' *' : ''}
                            </label>
                            <select
                                className="input"
                                aria-invalid={!!err}
                                defaultValue={paramsObj[key] ?? ''}
                                {...register(fieldName, baseRules)}
                            >
                                <option value="">—</option>
                                {p.options.map((opt) => (
                                    <option key={opt} value={opt}>
                                        {opt}
                                    </option>
                                ))}
                            </select>
                            {err && <span className="error-text">{err.message}</span>}
                        </div>
                    );
                }

                if (p.type === 'number') {
                    return (
                        <div className="field" key={p.id}>
                            <label>
                                {p.name}
                                {p.unit ? ` (${p.unit})` : ''}
                                {p.is_required ? ' *' : ''}
                            </label>
                            <input
                                type="number"
                                className="input"
                                aria-invalid={!!err}
                                {...register(fieldName, {
                                    ...baseRules,
                                    valueAsNumber: true,
                                    validate: (v) =>
                                        v === '' ||
                                        v === undefined ||
                                        !Number.isNaN(v) ||
                                        'Введите число',
                                })}
                            />
                            {err && <span className="error-text">{err.message}</span>}
                        </div>
                    );
                }

                return (
                    <div className="field" key={p.id}>
                        <label>
                            {p.name}
                            {p.unit ? ` (${p.unit})` : ''}
                            {p.is_required ? ' *' : ''}
                        </label>
                        <input
                            type="text"
                            className="input"
                            aria-invalid={!!err}
                            {...register(fieldName, baseRules)}
                        />
                        {err && <span className="error-text">{err.message}</span>}
                    </div>
                );
            })}
        </div>
    );
}
