package subcategory_repo

import (
	"context"
	"fmt"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *SubcatRepository) ListByCategory(ctx context.Context, categoryID uuid.UUID) ([]models.Subcategory, error) {
	rows, err := r.q.Query(ctx,
		`SELECT `+cols+` FROM subcategories WHERE category_id = $1 ORDER BY name`,
		categoryID)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("subcategory list: %w", err))
	}
	defer rows.Close()

	var out []models.Subcategory
	for rows.Next() {
		x, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("subcategory list scan: %w", err)
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *SubcatRepository) GetByID(ctx context.Context, id uuid.UUID) (models.Subcategory, error) {
	x, err := scan(r.q.QueryRow(ctx, `SELECT `+cols+` FROM subcategories WHERE id = $1`, id))
	if err != nil {
		return models.Subcategory{}, db.MapPgError(fmt.Errorf("subcategory get: %w", err))
	}
	return x, nil
}

func (r *SubcatRepository) Create(ctx context.Context, categoryID uuid.UUID, name, slug string) (models.Subcategory, error) {
	x, err := scan(r.q.QueryRow(ctx,
		`INSERT INTO subcategories (category_id, name, slug) VALUES ($1, $2, $3) RETURNING `+cols,
		categoryID, name, slug))
	if err != nil {
		return models.Subcategory{}, db.MapPgError(fmt.Errorf("subcategory create: %w", err))
	}
	return x, nil
}

func (r *SubcatRepository) Update(ctx context.Context, id uuid.UUID, categoryID *uuid.UUID, name, slug *string) (models.Subcategory, error) {
	const q = `
        UPDATE subcategories
        SET category_id = COALESCE($2, category_id),
            name        = COALESCE($3, name),
            slug        = COALESCE($4, slug)
        WHERE id = $1
        RETURNING ` + cols
	x, err := scan(r.q.QueryRow(ctx, q, id, categoryID, name, slug))
	if err != nil {
		return models.Subcategory{}, db.MapPgError(fmt.Errorf("subcategory update: %w", err))
	}
	return x, nil
}

func (r *SubcatRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.q.Exec(ctx, `DELETE FROM subcategories WHERE id = $1`, id)
	if err != nil {
		return db.MapPgError(fmt.Errorf("subcategory delete: %w", err))
	}
	if tag.RowsAffected() == 0 {
		return db.MapPgError(fmt.Errorf("subcategory delete: %w", pgx.ErrNoRows))
	}
	return nil
}
