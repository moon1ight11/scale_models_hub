import { useState } from 'react';

export function AdminFormModal({ title, fields, initial, error, isSaving, onCancel, onSubmit }) {
    const [values, setValues] = useState(() => {
        const v = {};
        for (const f of fields) {
            let init = initial?.[f.name];
            if (f.type === 'array') init = (init || []).join(', ');
            if (f.type === 'checkbox') init = !!init;
            if (init === undefined || init === null || init === '') {
                if (f.type === 'checkbox') init = false;
                else if (f.type === 'color') init = '#64748b';
                else init = '';
            }
            v[f.name] = init;
        }
        return v;
    });

    const set = (name, val) => setValues((s) => ({ ...s, [name]: val }));

    const handle = (e) => {
        e.preventDefault();
        const out = {};
        for (const f of fields) {
            let v = values[f.name];
            if (f.type === 'number') v = v === '' ? null : Number(v);
            if (f.type === 'checkbox') v = !!v;
            if (f.type === 'array')
                v = (v || '')
                    .split(',')
                    .map((s) => s.trim())
                    .filter(Boolean);
            out[f.name] = v;
        }
        onSubmit(out);
    };

    return (
        <div className="modal-backdrop" onClick={onCancel}>
            <form className="modal card" onClick={(e) => e.stopPropagation()} onSubmit={handle}>
                <h3 className="sub-title">{title}</h3>
                {error && <div className="banner error">{error}</div>}

                {fields.map((f) => (
                    <div className="field" key={f.name}>
                        <label>
                            {f.label}
                            {f.required ? ' *' : ''}
                        </label>
                        {f.type === 'checkbox' ? (
                            <input
                                type="checkbox"
                                checked={!!values[f.name]}
                                onChange={(e) => set(f.name, e.target.checked)}
                            />
                        ) : f.type === 'select' ? (
                            <select
                                className="input"
                                value={values[f.name]}
                                onChange={(e) => set(f.name, e.target.value)}
                            >
                                <option value="">—</option>
                                {(f.options || []).map((o) => (
                                    <option key={o.value} value={o.value}>
                                        {o.label}
                                    </option>
                                ))}
                            </select>
                        ) : f.type === 'color' ? (
                            <input
                                className="input"
                                type="color"
                                value={values[f.name] || '#64748b'}
                                onChange={(e) => set(f.name, e.target.value)}
                            />
                        ) : (
                            <input
                                className="input"
                                type={f.type === 'number' ? 'number' : 'text'}
                                value={values[f.name]}
                                onChange={(e) => set(f.name, e.target.value)}
                                required={f.required}
                                placeholder={f.placeholder}
                            />
                        )}
                    </div>
                ))}

                <div className="form-actions">
                    <button className="btn" type="submit" disabled={isSaving}>
                        {isSaving ? 'Сохраняем…' : 'Сохранить'}
                    </button>
                    <button className="btn ghost" type="button" onClick={onCancel}>
                        Отмена
                    </button>
                </div>
            </form>
        </div>
    );
}
