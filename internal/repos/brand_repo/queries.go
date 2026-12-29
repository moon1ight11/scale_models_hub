package brand_repo

import (
	"context"
	"fmt"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/db"

	"github.com/jackc/pgx/v5"
)

func (r *BrandRepository) ListByCategory(ctx context.Context, categoryID int64) ([]models.Brand, error) {
	rows, err := r.q.Query(ctx,
		`SELECT `+cols+` FROM brands WHERE category_id = $1 ORDER BY name`,
		categoryID)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("brand list: %w", err))
	}
	defer rows.Close()

	var out []models.Brand
	for rows.Next() {
		x, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("brand list scan: %w", err)
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *BrandRepository) GetByID(ctx context.Context, id int64) (models.Brand, error) {
	x, err := scan(r.q.QueryRow(ctx, `SELECT `+cols+` FROM brands WHERE id = $1`, id))
	if err != nil {
		return models.Brand{}, db.MapPgError(fmt.Errorf("brand get: %w", err))
	}
	return x, nil
}

func (r *BrandRepository) Create(ctx context.Context, categoryID int64, name string, country *string) (models.Brand, error) {
	x, err := scan(r.q.QueryRow(ctx,
		`INSERT INTO brands (category_id, name, country) VALUES ($1, $2, $3) RETURNING `+cols,
		categoryID, name, country))
	if err != nil {
		return models.Brand{}, db.MapPgError(fmt.Errorf("brand create: %w", err))
	}
	return x, nil
}

func (r *BrandRepository) Update(ctx context.Context, id int64, categoryID *int64, name, country *string, countrySet bool) (models.Brand, error) {
	const q = `
        UPDATE brands
        SET category_id = COALESCE($2, category_id),
            name        = COALESCE($3, name),
            country     = CASE WHEN $4::boolean THEN NULLIF($5, '') ELSE country END
        WHERE id = $1
        RETURNING ` + cols

	x, err := scan(r.q.QueryRow(ctx, q, id, categoryID, name, countrySet, country))
	if err != nil {
		return models.Brand{}, db.MapPgError(fmt.Errorf("brand update: %w", err))
	}
	return x, nil
}

func (r *BrandRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.q.Exec(ctx, `DELETE FROM brands WHERE id = $1`, id)
	if err != nil {
		return db.MapPgError(fmt.Errorf("brand delete: %w", err))
	}
	if tag.RowsAffected() == 0 {
		return db.MapPgError(fmt.Errorf("brand delete: %w", pgx.ErrNoRows))
	}
	return nil
}

func (r *BrandRepository) CountModelsWithDifferentCategory(ctx context.Context, brandID, newCategoryID int64) (int64, error) {
	var n int64
	err := r.q.QueryRow(ctx,
		`SELECT COUNT(*) FROM models WHERE brand_id = $1 AND category_id <> $2`,
		brandID, newCategoryID).Scan(&n)
	if err != nil {
		return 0, db.MapPgError(fmt.Errorf("brand count inconsistent: %w", err))
	}
	return n, nil
}
