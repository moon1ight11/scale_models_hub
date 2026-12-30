import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useMemo, useState } from 'react';
import { apiFetch } from '../../api/client.js';
import { useAuth } from '../auth/AuthProvider.jsx';

const schema = z.object({
    username: z.string().min(3, 'Минимум 3 символа'),
    city: z.string().optional(),
    phone: z.string().optional(),
});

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

function Donut({ items, labelKey, valueKey = 'count', size = 170 }) {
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

function BarChart({ items, labelKey, valueKey = 'count' }) {
    if (!items || items.length === 0) return <div className="muted">Нет данных</div>;
    const max = Math.max(...items.map((i) => Number(i[valueKey]) || 0), 1);

    return (
        <div className="bar-chart">
            {items.map((item, idx) => {
                const val = Number(item[valueKey]) || 0;
                const pct = Math.round((val / max) * 100);
                return (
                    <div className="bar-row" key={idx}>
                        <div className="bar-label">{String(item[labelKey] ?? '—')}</div>
                        <div className="bar-track">
                            <div className="bar-fill" style={{ width: `${pct}%` }} />
                        </div>
                        <div className="bar-value">{val}</div>
                    </div>
                );
            })}
        </div>
    );
}

function StatsView({ stats }) {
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

    const byDecade = useMemo(() => {
        const map = new Map();
        for (const row of stats?.by_year || []) {
            const y = Number(row.year);
            if (!y) continue;
            const dec = Math.floor(y / 10) * 10;
            map.set(dec, (map.get(dec) || 0) + (Number(row.count) || 0));
        }
        return Array.from(map.entries())
            .sort((a, b) => a[0] - b[0])
            .map(([dec, count]) => ({ decade: `${dec}-е`, count }));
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

            <div className="stats-section">
                <h3 className="sub-title">По десятилетиям выпуска</h3>
                <BarChart items={byDecade} labelKey="decade" />
            </div>
        </div>
    );
}

function ProfileEditModal({ user, onClose }) {
    const qc = useQueryClient();
    const [serverError, setServerError] = useState(null);
    const [saved, setSaved] = useState(false);

    const {
        register,
        handleSubmit,
        formState: { errors, isSubmitting },
    } = useForm({
        resolver: zodResolver(schema),
        defaultValues: {
            username: user?.username || '',
            city: user?.city || '',
            phone: user?.phone || '',
        },
    });

    const saveMut = useMutation({
        mutationFn: (payload) => apiFetch('/users/me', { method: 'PUT', body: payload }),
        onSuccess: () => {
            setSaved(true);
            qc.invalidateQueries({ queryKey: ['me'] });
            setTimeout(() => {
                setSaved(false);
                onClose();
            }, 800);
        },
    });

    const onSubmit = async (values) => {
        setServerError(null);
        try {
            await saveMut.mutateAsync(values);
        } catch (e) {
            setServerError(e.message || 'Не удалось сохранить');
        }
    };

    return (
        <div className="modal-backdrop" onClick={onClose}>
            <form
                className="modal card"
                onClick={(e) => e.stopPropagation()}
                onSubmit={handleSubmit(onSubmit)}
                noValidate
            >
                <h3 className="sub-title">Редактировать профиль</h3>
                {serverError && <div className="banner error">{serverError}</div>}
                {saved && <div className="banner success">Сохранено</div>}

                <div className="field">
                    <label>Username</label>
                    <input
                        className="input"
                        {...register('username')}
                        aria-invalid={!!errors.username}
                    />
                    {errors.username && (
                        <span className="error-text">{errors.username.message}</span>
                    )}
                </div>
                <div className="field">
                    <label>Город</label>
                    <input className="input" {...register('city')} />
                </div>
                <div className="field">
                    <label>Телефон</label>
                    <input className="input" {...register('phone')} />
                </div>

                <div className="form-actions">
                    <button className="btn" type="submit" disabled={isSubmitting}>
                        Сохранить
                    </button>
                    <button className="btn ghost" type="button" onClick={onClose}>
                        Отмена
                    </button>
                </div>
            </form>
        </div>
    );
}

export function ProfilePage() {
    const { user } = useAuth();
    const [editing, setEditing] = useState(false);

    const { data: stats } = useQuery({
        queryKey: ['stats'],
        queryFn: () => apiFetch('/users/me/stats'),
    });

    return (
        <div className="container">
            <div className="page-head">
                <h1 className="page-title">Профиль</h1>
                <button className="btn ghost" onClick={() => setEditing(true)}>
                    Редактировать профиль
                </button>
            </div>

            <div className="profile-summary card">
                <div>
                    <span className="muted">Username</span>
                    <div>{user?.username}</div>
                </div>
                <div>
                    <span className="muted">Город</span>
                    <div>{user?.city || '—'}</div>
                </div>
                <div>
                    <span className="muted">Телефон</span>
                    <div>{user?.phone || '—'}</div>
                </div>
                <div>
                    <span className="muted">Роль</span>
                    <div>{user?.role || '—'}</div>
                </div>
            </div>

            <h2 className="sub-title" style={{ marginTop: 24 }}>
                Статистика
            </h2>
            <StatsView stats={stats} />

            {editing && <ProfileEditModal user={user} onClose={() => setEditing(false)} />}
        </div>
    );
}
