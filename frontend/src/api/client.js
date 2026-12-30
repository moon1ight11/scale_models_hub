import { getCookie } from '../lib/cookies.js';

const API_BASE = (import.meta.env.VITE_API_URL || '/api').replace(/\/+$/, '');

export class ApiError extends Error {
    constructor({ status, code, message, details }) {
        super(message || 'Ошибка запроса');
        this.name = 'ApiError';
        this.status = status;
        this.code = code;
        this.details = details;
    }
}

let onUnauthorized = () => { };
export function setUnauthorizedHandler(fn) {
    onUnauthorized = fn;
}

export async function apiFetch(path, { method = 'GET', body, headers = {}, signal } = {}) {
    const isForm = body instanceof FormData;
    const finalHeaders = { ...headers };

    if (method !== 'GET' && method !== 'HEAD') {
        const csrf = getCookie('csrf_token');
        if (csrf) finalHeaders['X-CSRF-Token'] = csrf;
    }
    if (body != null && !isForm) {
        finalHeaders['Content-Type'] = 'application/json';
    }

    let res;
    try {
        res = await fetch(API_BASE + path, {
            method,
            credentials: 'include',
            headers: finalHeaders,
            body: body == null ? undefined : isForm ? body : JSON.stringify(body),
            signal,
        });
    } catch (e) {
        if (e.name === 'AbortError') throw e;
        throw new ApiError({ status: 0, code: 'NETWORK_ERROR', message: 'Сервер недоступен' });
    }

    if (res.status === 204) return null;

    const text = await res.text();
    let data = null;
    if (text) {
        try {
            data = JSON.parse(text);
        } catch {
            data = text;
        }
    }

    if (!res.ok) {
        const err = data?.error || {};
        const apiErr = new ApiError({
            status: res.status,
            code: err.code || `HTTP_${res.status}`,
            message: err.message || `Ошибка ${res.status}`,
            details: err.details,
        });
        if (res.status === 401) onUnauthorized(apiErr);
        throw apiErr;
    }
    return data;
}
