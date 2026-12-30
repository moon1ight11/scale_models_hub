import { createContext, useContext, useEffect, useMemo } from 'react';
import { useQuery, useQueryClient, useMutation } from '@tanstack/react-query';
import { authApi } from '../../api/auth.js';
import { setUnauthorizedHandler } from '../../api/client.js';

const AuthCtx = createContext(null);

export function AuthProvider({ children }) {
    const qc = useQueryClient();

    const meQuery = useQuery({
        queryKey: ['me'],
        queryFn: async () => {
            const d = await authApi.me();
            return d?.user ?? d;
        },
        retry: false,
        staleTime: 60_000,
    });

    const loginMut = useMutation({
        mutationFn: ({ username, password }) => authApi.login(username, password),
        onSuccess: (data) => {
            qc.setQueryData(['me'], data?.user ?? data);
        },
    });

    const registerMut = useMutation({
        mutationFn: (payload) => authApi.register(payload),
        onSuccess: (data) => {
            qc.setQueryData(['me'], data?.user ?? data);
        },
    });

    const logoutMut = useMutation({
        mutationFn: () => authApi.logout(),
        onSuccess: () => {
            qc.clear();
            qc.setQueryData(['me'], null);
        },
    });

    useEffect(() => {
        setUnauthorizedHandler(() => {
            qc.setQueryData(['me'], null);
        });
    }, [qc]);

    const user = meQuery.data ?? null;

    const value = useMemo(
        () => ({
            user,
            isLoading: meQuery.isLoading,
            isAuthenticated: !!user,
            login: loginMut.mutateAsync,
            register: registerMut.mutateAsync,
            logout: logoutMut.mutateAsync,
            isLoggingIn: loginMut.isPending,
            isRegistering: registerMut.isPending,
        }),
        [user, meQuery.isLoading, loginMut, registerMut, logoutMut],
    );

    return <AuthCtx.Provider value={value}>{children}</AuthCtx.Provider>;
}

export function useAuth() {
    const ctx = useContext(AuthCtx);
    if (!ctx) throw new Error('useAuth must be used within AuthProvider');
    return ctx;
}
