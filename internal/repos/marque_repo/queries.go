package marque_repo

import (
	"context"
	"fmt"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *MarqueRepository) ListByCategory(ctx context.Context, categoryID uuid.UUID) ([]models.Marque, error) {
	rows, err := r.q.Query(ctx,
		`SELECT `+cols+` FROM marques WHERE category_id = $1 ORDER BY name`,
		categoryID)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("marque list: %w", err))
	}
	defer rows.Close()

	var out []models.Marque
	for rows.Next() {
		x, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("marque list scan: %w", err)
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *MarqueRepository) GetByID(ctx context.Context, id uuid.UUID) (models.Marque, error) {
	x, err := scan(r.q.QueryRow(ctx, `SELECT `+cols+` FROM marques WHERE id = $1`, id))
	if err != nil {
		return models.Marque{}, db.MapPgError(fmt.Errorf("marque get: %w", err))
	}
	return x, nil
}

func (r *MarqueRepository) Create(ctx context.Context, categoryID uuid.UUID, name string) (models.Marque, error) {
	x, err := scan(r.q.QueryRow(ctx,
		`INSERT INTO marques (category_id, name) VALUES ($1, $2) RETURNING `+cols,
		categoryID, name))
	if err != nil {
		return models.Marque{}, db.MapPgError(fmt.Errorf("marque create: %w", err))
	}
	return x, nil
}

func (r *MarqueRepository) Update(ctx context.Context, id uuid.UUID, categoryID *uuid.UUID, name *string) (models.Marque, error) {
	const q = `
        UPDATE marques
        SET category_id = COALESCE($2, category_id),
            name        = COALESCE($3, name)
        WHERE id = $1
        RETURNING ` + cols

	x, err := scan(r.q.QueryRow(ctx, q, id, categoryID, name))
	if err != nil {
		return models.Marque{}, db.MapPgError(fmt.Errorf("marque update: %w", err))
	}
	return x, nil
}

func (r *MarqueRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.q.Exec(ctx, `DELETE FROM marques WHERE id = $1`, id)
	if err != nil {
		return db.MapPgError(fmt.Errorf("marque delete: %w", err))
	}
	if tag.RowsAffected() == 0 {
		return db.MapPgError(fmt.Errorf("marque delete: %w", pgx.ErrNoRows))
	}
	return nil
}

func (r *MarqueRepository) CountModelsWithDifferentCategory(ctx context.Context, marqueID, newCategoryID uuid.UUID) (int64, error) {
	var n int64
	err := r.q.QueryRow(ctx,
		`SELECT COUNT(*) FROM models WHERE marque_id = $1 AND category_id <> $2`,
		marqueID, newCategoryID).Scan(&n)
	if err != nil {
		return 0, db.MapPgError(fmt.Errorf("marque count inconsistent: %w", err))
	}
	return n, nil
}
