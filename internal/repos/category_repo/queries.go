package category_repo

import (
	"context"
	"fmt"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *CategoryRepository) List(ctx context.Context) ([]models.Category, error) {
	rows, err := r.q.Query(ctx, `SELECT `+cols+` FROM categories ORDER BY name`)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("category list: %w", err))
	}
	defer rows.Close()

	var out []models.Category
	for rows.Next() {
		c, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("category list scan: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *CategoryRepository) GetByID(ctx context.Context, id uuid.UUID) (models.Category, error) {
	c, err := scan(r.q.QueryRow(ctx, `SELECT `+cols+` FROM categories WHERE id = $1`, id))
	if err != nil {
		return models.Category{}, db.MapPgError(fmt.Errorf("category get: %w", err))
	}
	return c, nil
}

func (r *CategoryRepository) Create(ctx context.Context, name, slug string) (models.Category, error) {
	c, err := scan(r.q.QueryRow(ctx,
		`INSERT INTO categories (name, slug) VALUES ($1, $2) RETURNING `+cols,
		name, slug))
	if err != nil {
		return models.Category{}, db.MapPgError(fmt.Errorf("category create: %w", err))
	}
	return c, nil
}

func (r *CategoryRepository) Update(ctx context.Context, id uuid.UUID, name, slug *string) (models.Category, error) {
	const q = `
        UPDATE categories
        SET name = COALESCE($2, name),
            slug = COALESCE($3, slug)
        WHERE id = $1
        RETURNING ` + cols
	c, err := scan(r.q.QueryRow(ctx, q, id, name, slug))
	if err != nil {
		return models.Category{}, db.MapPgError(fmt.Errorf("category update: %w", err))
	}
	return c, nil
}

func (r *CategoryRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.q.Exec(ctx, `DELETE FROM categories WHERE id = $1`, id)
	if err != nil {
		return db.MapPgError(fmt.Errorf("category delete: %w", err))
	}
	if tag.RowsAffected() == 0 {
		return db.MapPgError(fmt.Errorf("category delete: %w", pgx.ErrNoRows))
	}
	return nil
}
