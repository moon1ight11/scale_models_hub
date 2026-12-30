import { apiFetch } from './client.js';

export const modelsApi = {
    list: (params) => {
        const qs = new URLSearchParams();
        Object.entries(params || {}).forEach(([k, v]) => {
            if (v !== undefined && v !== null && v !== '') qs.set(k, v);
        });
        const s = qs.toString();
        return apiFetch('/models' + (s ? `?${s}` : ''));
    },
    get: (id) => apiFetch(`/models/${id}`),
    create: (payload) => apiFetch('/models', { method: 'POST', body: payload }),
    update: (id, payload) => apiFetch(`/models/${id}`, { method: 'PUT', body: payload }),
    remove: (id) => apiFetch(`/models/${id}`, { method: 'DELETE' }),
    uploadImages: (id, files) => {
        const fd = new FormData();
        for (const f of files) fd.append('files', f);
        return apiFetch(`/models/${id}/images`, { method: 'POST', body: fd });
    },
    removeImage: (id, imageId) => apiFetch(`/models/${id}/images/${imageId}`, { method: 'DELETE' }),
};
