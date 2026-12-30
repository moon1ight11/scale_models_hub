import { apiFetch } from './client.js';

const crud = (base) => ({
    list: () => apiFetch(base),
    create: (payload) => apiFetch(base, { method: 'POST', body: payload }),
    update: (id, payload) => apiFetch(`${base}/${id}`, { method: 'PUT', body: payload }),
    remove: (id) => apiFetch(`${base}/${id}`, { method: 'DELETE' }),
});

export const adminApi = {
    stats: () => apiFetch('/admin/stats'),
    manufacturers: crud('/admin/manufacturers'),
    marques: crud('/admin/marques'),
    categories: crud('/admin/categories'),
    subcategories: crud('/admin/subcategories'),
    parameters: crud('/admin/parameters'),
    scales: crud('/admin/scales'),
};
