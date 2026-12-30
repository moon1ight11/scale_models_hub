import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { Layout } from './components/Layout.jsx';
import { ProtectedRoute, AdminRoute } from './components/ProtectedRoute.jsx';

import { LoginPage } from './pages/LoginPage.jsx';
import { RegisterPage } from './pages/RegisterPage.jsx';
import { FeedPage } from './pages/FeedPage.jsx';
import { ModelPage } from './pages/ModelPage.jsx';
import { ModelFormPage } from './pages/ModelFormPage.jsx';
import { MyGaragePage } from './pages/MyGaragePage.jsx';
import { ProfilePage } from './pages/ProfilePage.jsx';

import { AdminLayout } from './pages/admin/AdminLayout.jsx';
import { AdminCategoriesPage } from './pages/admin/AdminCategoriesPage.jsx';
import { AdminSubcategoriesPage } from './pages/admin/AdminSubcategoriesPage.jsx';
import { AdminBrandsPage } from './pages/admin/AdminBrandsPage.jsx';
import { AdminParametersPage } from './pages/admin/AdminParametersPage.jsx';
import { AdminScalesPage } from './pages/admin/AdminScalesPage.jsx';

export function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route element={<Layout />}>
          <Route path="/login" element={<LoginPage />} />
          <Route path="/register" element={<RegisterPage />} />

          <Route path="/" element={<ProtectedRoute><FeedPage /></ProtectedRoute>} />
          <Route path="/models/new" element={<ProtectedRoute><ModelFormPage mode="create" /></ProtectedRoute>} />
          <Route path="/models/:id" element={<ProtectedRoute><ModelPage /></ProtectedRoute>} />
          <Route path="/models/:id/edit" element={<ProtectedRoute><ModelFormPage mode="edit" /></ProtectedRoute>} />
          <Route path="/garage" element={<ProtectedRoute><MyGaragePage /></ProtectedRoute>} />
          <Route path="/profile" element={<ProtectedRoute><ProfilePage /></ProtectedRoute>} />

          <Route path="/admin" element={<AdminRoute><AdminLayout /></AdminRoute>}>
            <Route index element={<Navigate to="categories" replace />} />
            <Route path="categories" element={<AdminCategoriesPage />} />
            <Route path="subcategories" element={<AdminSubcategoriesPage />} />
            <Route path="brands" element={<AdminBrandsPage />} />
            <Route path="parameters" element={<AdminParametersPage />} />
            <Route path="scales" element={<AdminScalesPage />} />
          </Route>

          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}