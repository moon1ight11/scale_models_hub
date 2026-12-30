import { useMemo } from 'react';

const PALETTE = [
    '#4f8cff',
    '#22c55e',
    '#f59e0b',
    '#ef4444',
    '#a855f7',
    '#06b6d4',
    '#eab308',
    '#ec4899',
    '#14b8a6',
    '#f97316',
];

export function Donut({ items, labelKey, valueKey = 'count', size = 170 }) {
    const total = items.reduce((s, i) => s + (Number(i[valueKey]) || 0), 0);
    if (!total) return <div className="muted">Нет данных</div>;

    const r = size / 2 - 14;
    const c = 2 * Math.PI * r;
    let offset = 0;

    return (
        <div className="donut-wrap">
            <svg width={size} height={size} viewBox={`0 0 ${size} ${size}`}>
                <circle
                    cx={size / 2}
                    cy={size / 2}
                    r={r}
                    fill="none"
                    stroke="var(--surface-2)"
                    strokeWidth="14"
                />
                {items.map((item, i) => {
                    const val = Number(item[valueKey]) || 0;
                    const dash = (val / total) * c;
                    const el = (
                        <circle
                            key={i}
                            cx={size / 2}
                            cy={size / 2}
                            r={r}
                            fill="none"
                            stroke={PALETTE[i % PALETTE.length]}
                            strokeWidth="14"
                            strokeDasharray={`${dash} ${c - dash}`}
                            strokeDashoffset={-offset}
                            transform={`rotate(-90 ${size / 2} ${size / 2})`}
                        />
                    );
                    offset += dash;
                    return el;
                })}
                <text
                    x="50%"
                    y="50%"
                    textAnchor="middle"
                    dominantBaseline="central"
                    className="donut-total"
                >
                    {total}
                </text>
            </svg>
            <ul className="donut-legend">
                {items.map((item, i) => (
                    <li key={i}>
                        <span
                            className="donut-dot"
                            style={{ background: PALETTE[i % PALETTE.length] }}
                        />
                        <span className="donut-label">{String(item[labelKey] ?? '—')}</span>
                        <span className="donut-val">{Number(item[valueKey]) || 0}</span>
                    </li>
                ))}
            </ul>
        </div>
    );
}

/**
 * @param {object} props
 * @param {object} props.stats данные статистики с бэкенда
 * @param {number} [props.totalUsers] общее число пользователей
 * @param {boolean} [props.showUsers] показывать карточку с числом пользователей
 */
export function StatsView({ stats, totalUsers, showUsers = false }) {
    const subByCategory = useMemo(() => {
        const map = new Map();
        for (const row of stats?.by_subcategory || []) {
            const cat = row.category_name || 'Без категории';
            if (!map.has(cat)) map.set(cat, []);
            map.get(cat).push({
                subcategory_name: row.subcategory_name,
                count: row.count,
            });
        }
        return Array.from(map.entries()).map(([category_name, items]) => ({
            category_name,
            items,
        }));
    }, [stats]);

    if (!stats) return <div className="muted">Загрузка…</div>;

    const total = stats.total_models ?? 0;

    return (
        <div className="stats-page">
            <div className="stats-grid">
                <div className="stat-card">
                    <div className="stat-value">{total}</div>
                    <div className="stat-label muted">Всего моделей</div>
                </div>
                {showUsers && (
                    <div className="stat-card">
                        <div className="stat-value">{totalUsers ?? 0}</div>
                        <div className="stat-label muted">Всего пользователей</div>
                    </div>
                )}
            </div>

            <div className="donut-grid">
                <div className="donut-card">
                    <div className="sub-title" style={{ fontSize: 14 }}>
                        По категориям
                    </div>
                    <Donut items={stats.by_category || []} labelKey="category_name" />
                </div>
                <div className="donut-card">
                    <div className="sub-title" style={{ fontSize: 14 }}>
                        По масштабам
                    </div>
                    <Donut items={stats.by_scale || []} labelKey="scale_value" />
                </div>
            </div>

            <div className="stats-section">
                <h3 className="sub-title">Подкатегории по категориям</h3>
                {subByCategory.length === 0 && <div className="muted">Нет данных</div>}
                <div className="donut-grid">
                    {subByCategory.map((cat) => (
                        <div className="donut-card" key={cat.category_name}>
                            <div className="sub-title" style={{ fontSize: 14 }}>
                                {cat.category_name}
                            </div>
                            <Donut items={cat.items} labelKey="subcategory_name" size={150} />
                        </div>
                    ))}
                </div>
            </div>
        </div>
    );
}
