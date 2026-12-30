package manufacturer_repo

import (
	"context"
	"fmt"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *ManufacturerRepository) ListByCategory(ctx context.Context, categoryID uuid.UUID) ([]models.Manufacturer, error) {
	rows, err := r.q.Query(ctx,
		`SELECT `+cols+` FROM manufacturers WHERE category_id = $1 ORDER BY name`,
		categoryID)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("manufacturer list: %w", err))
	}
	defer rows.Close()

	var out []models.Manufacturer
	for rows.Next() {
		x, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("manufacturer list scan: %w", err)
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *ManufacturerRepository) GetByID(ctx context.Context, id uuid.UUID) (models.Manufacturer, error) {
	x, err := scan(r.q.QueryRow(ctx, `SELECT `+cols+` FROM manufacturers WHERE id = $1`, id))
	if err != nil {
		return models.Manufacturer{}, db.MapPgError(fmt.Errorf("manufacturer get: %w", err))
	}
	return x, nil
}

func (r *ManufacturerRepository) Create(ctx context.Context, categoryID uuid.UUID, name string, country *string) (models.Manufacturer, error) {
	x, err := scan(r.q.QueryRow(ctx,
		`INSERT INTO manufacturers (category_id, name, country) VALUES ($1, $2, $3) RETURNING `+cols,
		categoryID, name, country))
	if err != nil {
		return models.Manufacturer{}, db.MapPgError(fmt.Errorf("manufacturer create: %w", err))
	}
	return x, nil
}

func (r *ManufacturerRepository) Update(ctx context.Context, id uuid.UUID, categoryID *uuid.UUID, name, country *string, countrySet bool) (models.Manufacturer, error) {
	const q = `
        UPDATE manufacturers
        SET category_id = COALESCE($2, category_id),
            name        = COALESCE($3, name),
            country     = CASE WHEN $4::boolean THEN NULLIF($5, '') ELSE country END
        WHERE id = $1
        RETURNING ` + cols

	x, err := scan(r.q.QueryRow(ctx, q, id, categoryID, name, countrySet, country))
	if err != nil {
		return models.Manufacturer{}, db.MapPgError(fmt.Errorf("manufacturer update: %w", err))
	}
	return x, nil
}

func (r *ManufacturerRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.q.Exec(ctx, `DELETE FROM manufacturers WHERE id = $1`, id)
	if err != nil {
		return db.MapPgError(fmt.Errorf("manufacturer delete: %w", err))
	}
	if tag.RowsAffected() == 0 {
		return db.MapPgError(fmt.Errorf("manufacturer delete: %w", pgx.ErrNoRows))
	}
	return nil
}

func (r *ManufacturerRepository) CountModelsWithDifferentCategory(ctx context.Context, manufacturerID, newCategoryID uuid.UUID) (int64, error) {
	var n int64
	err := r.q.QueryRow(ctx,
		`SELECT COUNT(*) FROM models WHERE manufacturer_id = $1 AND category_id <> $2`,
		manufacturerID, newCategoryID).Scan(&n)
	if err != nil {
		return 0, db.MapPgError(fmt.Errorf("manufacturer count inconsistent: %w", err))
	}
	return n, nil
}
