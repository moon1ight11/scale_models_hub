export function Pagination({ page, limit, total, onPage }) {
    const pages = Math.max(1, Math.ceil(total / limit));
    if (pages <= 1) return null;
    return (
        <div className="pagination">
            <button className="btn ghost" disabled={page <= 1} onClick={() => onPage(page - 1)}>
                ←
            </button>
            <span className="muted">
                Стр. {page} из {pages}
            </span>
            <button className="btn ghost" disabled={page >= pages} onClick={() => onPage(page + 1)}>
                →
            </button>
        </div>
    );
}
