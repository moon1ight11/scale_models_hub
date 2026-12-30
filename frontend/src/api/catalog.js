import { apiFetch } from './client.js';

export const catalogApi = {
    categories: () => apiFetch('/categories'),
    subcategories: (categoryId) => apiFetch(`/categories/${categoryId}/subcategories`),
    brands: (categoryId) => apiFetch(`/brands?category_id=${categoryId}`),
    scales: () => apiFetch('/scales'),
    parameters: (subcategoryId) => apiFetch(`/subcategories/${subcategoryId}/parameters`),
};
