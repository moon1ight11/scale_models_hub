import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Link, useNavigate } from 'react-router-dom';
import { useState } from 'react';
import { useAuth } from './AuthProvider.jsx';
import { ApiError } from '../../api/client.js';

const schema = z
    .object({
        username: z.string().min(3, 'Минимум 3 символа'),
        password: z.string().min(6, 'Минимум 6 символов'),
        confirm_password: z.string(),
        city: z.string().optional(),
        phone: z.string().optional(),
    })
    .refine((v) => v.password === v.confirm_password, {
        path: ['confirm_password'],
        message: 'Пароли не совпадают',
    });

export function RegisterPage() {
    const { register: doRegister } = useAuth();
    const nav = useNavigate();
    const [serverError, setServerError] = useState(null);

    const {
        register,
        handleSubmit,
        formState: { errors, isSubmitting },
    } = useForm({
        resolver: zodResolver(schema),
        defaultValues: { username: '', password: '', confirm_password: '', city: '', phone: '' },
    });

    const onSubmit = async (values) => {
        setServerError(null);
        try {
            await doRegister(values);
            nav('/', { replace: true });
        } catch (e) {
            if (e instanceof ApiError && e.status === 409)
                setServerError('Пользователь уже существует');
            else setServerError(e.message || 'Не удалось зарегистрироваться');
        }
    };

    return (
        <div className="auth-wrap">
            <form className="card auth-card" onSubmit={handleSubmit(onSubmit)} noValidate>
                <h1>Регистрация</h1>
                <p className="sub">Создайте аккаунт ScaleModelsHub</p>

                {serverError && <div className="banner error">{serverError}</div>}

                <div className="field">
                    <label htmlFor="username">Username</label>
                    <input
                        id="username"
                        className="input"
                        autoComplete="username"
                        aria-invalid={!!errors.username}
                        {...register('username')}
                    />
                    {errors.username && (
                        <span className="error-text">{errors.username.message}</span>
                    )}
                </div>

                <div className="field">
                    <label htmlFor="password">Пароль</label>
                    <input
                        id="password"
                        type="password"
                        className="input"
                        autoComplete="new-password"
                        aria-invalid={!!errors.password}
                        {...register('password')}
                    />
                    {errors.password && (
                        <span className="error-text">{errors.password.message}</span>
                    )}
                </div>

                <div className="field">
                    <label htmlFor="confirm_password">Повторите пароль</label>
                    <input
                        id="confirm_password"
                        type="password"
                        className="input"
                        autoComplete="new-password"
                        aria-invalid={!!errors.confirm_password}
                        {...register('confirm_password')}
                    />
                    {errors.confirm_password && (
                        <span className="error-text">{errors.confirm_password.message}</span>
                    )}
                </div>

                <div className="field">
                    <label htmlFor="city">Город (необязательно)</label>
                    <input id="city" className="input" {...register('city')} />
                </div>

                <div className="field">
                    <label htmlFor="phone">Телефон (необязательно)</label>
                    <input id="phone" className="input" {...register('phone')} />
                </div>

                <button className="btn block" type="submit" disabled={isSubmitting}>
                    {isSubmitting ? 'Создаём…' : 'Создать аккаунт'}
                </button>

                <div className="auth-footer">
                    Уже есть аккаунт? <Link to="/login">Войти</Link>
                </div>
            </form>
        </div>
    );
}
