import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { useState } from 'react';
import { useAuth } from './AuthProvider.jsx';
import { ApiError } from '../../api/client.js';

const schema = z.object({
    username: z.string().min(1, 'Введите username'),
    password: z.string().min(1, 'Введите пароль'),
});

export function LoginPage() {
    const { login } = useAuth();
    const nav = useNavigate();
    const loc = useLocation();
    const [serverError, setServerError] = useState(null);

    const {
        register,
        handleSubmit,
        formState: { errors, isSubmitting },
    } = useForm({
        resolver: zodResolver(schema),
        defaultValues: { username: '', password: '' },
    });

    const onSubmit = async (values) => {
        setServerError(null);
        try {
            await login(values);
            const to = loc.state?.from?.pathname || '/';
            nav(to, { replace: true });
        } catch (e) {
            if (e instanceof ApiError) {
                if (e.status === 429) setServerError('Слишком много попыток. Попробуйте позже.');
                else setServerError(e.message);
            } else {
                setServerError('Не удалось войти');
            }
        }
    };

    return (
        <div className="auth-wrap">
            <form className="card auth-card" onSubmit={handleSubmit(onSubmit)} noValidate>
                <h1>Вход</h1>
                <p className="sub">Войдите в ScaleModelsHub</p>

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
                        autoComplete="current-password"
                        aria-invalid={!!errors.password}
                        {...register('password')}
                    />
                    {errors.password && (
                        <span className="error-text">{errors.password.message}</span>
                    )}
                </div>

                <button className="btn block" type="submit" disabled={isSubmitting}>
                    {isSubmitting ? 'Входим…' : 'Войти'}
                </button>

                <div className="auth-footer">
                    Нет аккаунта? <Link to="/register">Зарегистрироваться</Link>
                </div>
            </form>
        </div>
    );
}
