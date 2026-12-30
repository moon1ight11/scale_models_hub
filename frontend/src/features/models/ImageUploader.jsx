import { useRef, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { modelsApi } from '../../api/models.js';

const MAX_FILES = 5;
const MAX_SIZE = 5 * 1024 * 1024;
const ACCEPT = ['image/jpeg', 'image/png', 'image/webp'];

export function ImageUploader({ modelId, existingCount = 0 }) {
    const qc = useQueryClient();
    const inputRef = useRef(null);
    const [error, setError] = useState(null);
    const [busy, setBusy] = useState(false);

    const onPick = async (e) => {
        setError(null);
        const files = Array.from(e.target.files || []);
        e.target.value = '';
        if (!files.length) return;

        if (existingCount + files.length > MAX_FILES) {
            setError(`Максимум ${MAX_FILES} фото на модель`);
            return;
        }
        for (const f of files) {
            if (!ACCEPT.includes(f.type)) {
                setError(`Недопустимый тип: ${f.name}`);
                return;
            }
            if (f.size > MAX_SIZE) {
                setError(`Файл больше 5 МБ: ${f.name}`);
                return;
            }
        }

        setBusy(true);
        try {
            await modelsApi.uploadImages(modelId, files);

            const key = ['model', String(modelId)];
            const fresh = await qc.fetchQuery({
                queryKey: key,
                queryFn: () => modelsApi.get(modelId),
                staleTime: 0,
            });
            qc.setQueryData(key, fresh);

            await qc.invalidateQueries({ queryKey: ['models'] });
        } catch (err) {
            setError(err.message || 'Не удалось загрузить');
        } finally {
            setBusy(false);
        }
    };

    return (
        <div className="uploader">
            <input
                ref={inputRef}
                type="file"
                accept={ACCEPT.join(',')}
                multiple
                hidden
                onChange={onPick}
            />
            <button
                type="button"
                className="btn"
                disabled={busy || existingCount >= MAX_FILES}
                onClick={() => inputRef.current?.click()}
            >
                {busy ? 'Загружаем…' : 'Добавить фото'}
            </button>
            <span className="muted" style={{ marginLeft: 8 }}>
                {existingCount}/{MAX_FILES}
            </span>
            {error && (
                <div className="banner error" style={{ marginTop: 8 }}>
                    {error}
                </div>
            )}
        </div>
    );
}
