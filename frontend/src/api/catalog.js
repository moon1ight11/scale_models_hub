import { apiFetch } from './client.js';

export const catalogApi = {
    categories: () => apiFetch('/categories'),
    subcategories: (categoryId) => apiFetch(`/categories/${categoryId}/subcategories`),
    manufacturers: (categoryId) => apiFetch(`/manufacturers?category_id=${categoryId}`),
    marques: (categoryId) => apiFetch(`/marques?category_id=${categoryId}`),
    scales: () => apiFetch('/scales'),
    parameters: (subcategoryId) => apiFetch(`/subcategories/${subcategoryId}/parameters`),
};
