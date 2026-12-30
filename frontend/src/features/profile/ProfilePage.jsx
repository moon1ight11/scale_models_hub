import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { apiFetch } from '../../api/client.js';
import { authApi } from '../../api/auth.js';
import { useAuth } from '../auth/AuthProvider.jsx';
import { StatsView } from '../stats/StatsView.jsx';

const schema = z.object({
    username: z.string().min(3, 'Минимум 3 символа'),
    city: z.string().optional(),
    phone: z.string().optional(),
});

const passwordSchema = z
    .object({
        current_password: z.string().min(1, 'Введите текущий пароль'),
        new_password: z
            .string()
            .min(8, 'Минимум 8 символов')
            .regex(/[A-Za-z]/, 'Нужна хотя бы одна буква')
            .regex(/\d/, 'Нужна хотя бы одна цифра'),
        confirm_password: z.string().min(1, 'Повторите пароль'),
    })
    .refine((d) => d.new_password === d.confirm_password, {
        message: 'Пароли не совпадают',
        path: ['confirm_password'],
    });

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

function ChangePasswordModal({ onClose }) {
    const [serverError, setServerError] = useState(null);
    const [saved, setSaved] = useState(false);

    const {
        register,
        handleSubmit,
        formState: { errors, isSubmitting },
    } = useForm({
        resolver: zodResolver(passwordSchema),
        defaultValues: {
            current_password: '',
            new_password: '',
            confirm_password: '',
        },
    });

    const changeMut = useMutation({
        mutationFn: (payload) => authApi.changePassword(payload),
        onSuccess: () => {
            setSaved(true);
            setTimeout(() => {
                setSaved(false);
                onClose();
            }, 900);
        },
    });

    const onSubmit = async (values) => {
        setServerError(null);
        try {
            await changeMut.mutateAsync(values);
        } catch (e) {
            setServerError(e.message || 'Не удалось сменить пароль');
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
                <h3 className="sub-title">Смена пароля</h3>
                {serverError && <div className="banner error">{serverError}</div>}
                {saved && <div className="banner success">Пароль изменён</div>}

                <div className="field">
                    <label>Текущий пароль</label>
                    <input
                        className="input"
                        type="password"
                        autoComplete="current-password"
                        {...register('current_password')}
                        aria-invalid={!!errors.current_password}
                    />
                    {errors.current_password && (
                        <span className="error-text">{errors.current_password.message}</span>
                    )}
                </div>
                <div className="field">
                    <label>Новый пароль</label>
                    <input
                        className="input"
                        type="password"
                        autoComplete="new-password"
                        {...register('new_password')}
                        aria-invalid={!!errors.new_password}
                    />
                    {errors.new_password && (
                        <span className="error-text">{errors.new_password.message}</span>
                    )}
                </div>
                <div className="field">
                    <label>Повторите новый пароль</label>
                    <input
                        className="input"
                        type="password"
                        autoComplete="new-password"
                        {...register('confirm_password')}
                        aria-invalid={!!errors.confirm_password}
                    />
                    {errors.confirm_password && (
                        <span className="error-text">{errors.confirm_password.message}</span>
                    )}
                </div>

                <div className="form-actions">
                    <button className="btn" type="submit" disabled={isSubmitting}>
                        Сменить пароль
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
    const [changingPassword, setChangingPassword] = useState(false);

    const { data: stats } = useQuery({
        queryKey: ['stats'],
        queryFn: () => apiFetch('/users/me/stats'),
    });

    return (
        <div className="container">
            <div className="page-head">
                <h1 className="page-title">Профиль</h1>
                <div style={{ display: 'flex', gap: 8 }}>
                    <button className="btn ghost" onClick={() => setChangingPassword(true)}>
                        Сменить пароль
                    </button>
                    <button className="btn ghost" onClick={() => setEditing(true)}>
                        Редактировать профиль
                    </button>
                </div>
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
            {changingPassword && <ChangePasswordModal onClose={() => setChangingPassword(false)} />}
        </div>
    );
}
