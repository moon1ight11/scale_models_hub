import { apiFetch } from './client.js';

export const authApi = {
    me: () => apiFetch('/auth/me'),
    login: (username, password) =>
        apiFetch('/auth/login', { method: 'POST', body: { username, password } }),
    register: (payload) =>
        apiFetch('/auth/register', { method: 'POST', body: payload }),
    logout: () => apiFetch('/auth/logout', { method: 'POST' }),
};