import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { Layout } from '../components/Layout.jsx';
import { ProtectedRoute, AdminRoute } from '../features/auth/ProtectedRoute.jsx';

import { LoginPage } from '../features/auth/LoginPage.jsx';
import { RegisterPage } from '../features/auth/RegisterPage.jsx';
import { FeedPage } from '../features/models/FeedPage.jsx';
import { ModelPage } from '../features/models/ModelPage.jsx';
import { ModelFormPage } from '../features/models/ModelFormPage.jsx';
import { MyGaragePage } from '../features/models/MyGaragePage.jsx';
import { ProfilePage } from '../features/profile/ProfilePage.jsx';

import { AdminLayout } from '../features/admin/AdminLayout.jsx';
import { AdminStatsPage } from '../features/admin/AdminStatsPage.jsx';
import { AdminCategoriesPage } from '../features/admin/AdminCategoriesPage.jsx';
import { AdminSubcategoriesPage } from '../features/admin/AdminSubcategoriesPage.jsx';
import { AdminManufacturersPage } from '../features/admin/AdminManufacturersPage.jsx';
import { AdminMarquesPage } from '../features/admin/AdminMarquesPage.jsx';
import { AdminParametersPage } from '../features/admin/AdminParametersPage.jsx';
import { AdminScalesPage } from '../features/admin/AdminScalesPage.jsx';

export function App() {
    return (
        <BrowserRouter>
            <Routes>
                <Route element={<Layout />}>
                    <Route path="/login" element={<LoginPage />} />
                    <Route path="/register" element={<RegisterPage />} />

                    <Route
                        path="/"
                        element={
                            <ProtectedRoute>
                                <FeedPage />
                            </ProtectedRoute>
                        }
                    />
                    <Route
                        path="/models/new"
                        element={
                            <ProtectedRoute>
                                <ModelFormPage mode="create" />
                            </ProtectedRoute>
                        }
                    />
                    <Route
                        path="/models/:id"
                        element={
                            <ProtectedRoute>
                                <ModelPage />
                            </ProtectedRoute>
                        }
                    />
                    <Route
                        path="/models/:id/edit"
                        element={
                            <ProtectedRoute>
                                <ModelFormPage mode="edit" />
                            </ProtectedRoute>
                        }
                    />
                    <Route
                        path="/garage"
                        element={
                            <ProtectedRoute>
                                <MyGaragePage />
                            </ProtectedRoute>
                        }
                    />
                    <Route
                        path="/profile"
                        element={
                            <ProtectedRoute>
                                <ProfilePage />
                            </ProtectedRoute>
                        }
                    />

                    <Route
                        path="/admin"
                        element={
                            <AdminRoute>
                                <AdminLayout />
                            </AdminRoute>
                        }
                    >
                        <Route index element={<Navigate to="stats" replace />} />
                        <Route path="stats" element={<AdminStatsPage />} />
                        <Route path="categories" element={<AdminCategoriesPage />} />
                        <Route path="subcategories" element={<AdminSubcategoriesPage />} />
                        <Route path="manufacturers" element={<AdminManufacturersPage />} />
                        <Route path="marques" element={<AdminMarquesPage />} />
                        <Route path="parameters" element={<AdminParametersPage />} />
                        <Route path="scales" element={<AdminScalesPage />} />
                    </Route>

                    <Route path="*" element={<Navigate to="/" replace />} />
                </Route>
            </Routes>
        </BrowserRouter>
    );
}
