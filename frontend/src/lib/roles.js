export function isAdmin(user) {
    return !!user && (user.role === 'admin' || user.is_admin === true);
}
