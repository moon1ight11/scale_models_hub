import { useState } from 'react';
import { AdminFormModal } from './AdminFormModal.jsx';

export function AdminTable({
    title,
    rows,
    isLoading,
    error,
    columns,
    fields,
    onCreate,
    onUpdate,
    onRemove,
    isSaving,
    titleKey = 'name',
}) {
    const [editing, setEditing] = useState(null);
    const [formError, setFormError] = useState(null);
    const [actionError, setActionError] = useState(null);

    const openCreate = () => {
        setFormError(null);
        setActionError(null);
        setEditing({});
    };
    const openEdit = (row) => {
        setFormError(null);
        setActionError(null);
        setEditing(row);
    };
    const close = () => {
        setEditing(null);
        setFormError(null);
    };

    const submit = async (values) => {
        setFormError(null);
        try {
            if (editing && editing.id) await onUpdate(editing.id, values);
            else await onCreate(values);
            close();
        } catch (e) {
            setFormError(e.message || 'Ошибка сохранения');
        }
    };

    const remove = async (row) => {
        setActionError(null);
        if (!confirm(`Удалить «${row[titleKey] ?? row.id}»?`)) return;
        try {
            await onRemove(row.id);
        } catch (e) {
            setActionError(e.message || 'Ошибка удаления');
        }
    };

    return (
        <div className="card">
            <div className="page-head">
                <h2 className="sub-title" style={{ margin: 0 }}>
                    {title}
                </h2>
                <button className="btn" onClick={openCreate}>
                    Добавить
                </button>
            </div>

            {actionError && <div className="banner error">{actionError}</div>}
            {isLoading && <div className="muted">Загрузка…</div>}
            {error && <div className="banner error">{error.message}</div>}

            {rows && (
                <div className="table-wrap">
                    <table className="table">
                        <thead>
                            <tr>
                                {columns.map((c) => (
                                    <th key={c.key}>{c.label}</th>
                                ))}
                                <th />
                            </tr>
                        </thead>
                        <tbody>
                            {rows.map((r) => (
                                <tr key={r.id}>
                                    {columns.map((c) => (
                                        <td key={c.key}>{String(r[c.key] ?? '—')}</td>
                                    ))}
                                    <td className="table-actions">
                                        <button className="btn ghost" onClick={() => openEdit(r)}>
                                            Изменить
                                        </button>
                                        <button className="btn ghost" onClick={() => remove(r)}>
                                            Удалить
                                        </button>
                                    </td>
                                </tr>
                            ))}
                            {rows.length === 0 && (
                                <tr>
                                    <td colSpan={columns.length + 1} className="muted">
                                        Пусто
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            )}

            {editing && (
                <AdminFormModal
                    title={editing.id ? `Изменить: ${editing[titleKey] ?? ''}` : 'Создать'}
                    fields={fields}
                    initial={editing}
                    error={formError}
                    isSaving={isSaving}
                    onCancel={close}
                    onSubmit={submit}
                />
            )}
        </div>
    );
}
