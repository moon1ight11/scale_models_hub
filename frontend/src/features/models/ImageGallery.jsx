import { useEffect, useState } from 'react';

export function ImageGallery({ images, onRemove, canEdit }) {
    const [active, setActive] = useState(0);
    const [lightbox, setLightbox] = useState(false);

    useEffect(() => {
        if (active >= (images?.length || 0)) setActive(0);
    }, [images, active]);

    useEffect(() => {
        if (!lightbox) return;
        const onKey = (e) => {
            if (e.key === 'Escape') setLightbox(false);
            if (e.key === 'ArrowRight') setActive((a) => Math.min(a + 1, images.length - 1));
            if (e.key === 'ArrowLeft') setActive((a) => Math.max(a - 1, 0));
        };
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    }, [lightbox, images]);

    if (!images?.length) {
        return <div className="gallery-empty muted">Фото нет</div>;
    }

    const current = images[Math.min(active, images.length - 1)];

    return (
        <div className="gallery">
            <div
                className="gallery__main"
                role="button"
                tabIndex={0}
                onClick={() => setLightbox(true)}
                onKeyDown={(e) => {
                    if (e.key === 'Enter') setLightbox(true);
                }}
                title="Открыть на весь экран"
            >
                <img src={current.file_path} alt="" />
            </div>

            {images.length > 1 && (
                <div className="gallery__thumbs">
                    {images.map((img, i) => (
                        <button
                            key={img.id}
                            className={'gallery__thumb' + (i === active ? ' active' : '')}
                            onClick={() => setActive(i)}
                            type="button"
                            title={`Фото ${i + 1}`}
                        >
                            <img src={img.file_path} alt="" />
                        </button>
                    ))}
                </div>
            )}

            {canEdit && (
                <div className="gallery__actions">
                    <button
                        className="btn ghost"
                        type="button"
                        onClick={() => onRemove?.(current.id)}
                    >
                        Удалить фото {active + 1} из {images.length}
                    </button>
                </div>
            )}

            {lightbox && (
                <div className="lightbox" onClick={() => setLightbox(false)}>
                    <button
                        className="lightbox__close"
                        onClick={() => setLightbox(false)}
                        aria-label="Закрыть"
                    >
                        ✕
                    </button>

                    {images.length > 1 && (
                        <button
                            className="lightbox__nav lightbox__nav--prev"
                            onClick={(e) => {
                                e.stopPropagation();
                                setActive((a) => Math.max(a - 1, 0));
                            }}
                            disabled={active === 0}
                            aria-label="Предыдущее"
                        >
                            ‹
                        </button>
                    )}

                    <img
                        className="lightbox__img"
                        src={current.file_path}
                        alt=""
                        onClick={(e) => e.stopPropagation()}
                    />

                    {images.length > 1 && (
                        <button
                            className="lightbox__nav lightbox__nav--next"
                            onClick={(e) => {
                                e.stopPropagation();
                                setActive((a) => Math.min(a + 1, images.length - 1));
                            }}
                            disabled={active === images.length - 1}
                            aria-label="Следующее"
                        >
                            ›
                        </button>
                    )}

                    <div className="lightbox__counter">
                        {active + 1} / {images.length}
                    </div>
                </div>
            )}
        </div>
    );
}
