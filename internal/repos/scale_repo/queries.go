package scale_repo

import (
	"context"
	"fmt"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const cols = `id, value, ratio, color`

func (r *ScaleRepository) List(ctx context.Context) ([]models.Scale, error) {
	rows, err := r.q.Query(ctx, `SELECT `+cols+` FROM scales ORDER BY ratio, value`)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("scale list: %w", err))
	}
	defer rows.Close()

	var out []models.Scale
	for rows.Next() {
		var s models.Scale
		if err := rows.Scan(&s.ID, &s.Value, &s.Ratio, &s.Color); err != nil {
			return nil, fmt.Errorf("scale list scan: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *ScaleRepository) GetByID(ctx context.Context, id uuid.UUID) (models.Scale, error) {
	var s models.Scale
	err := r.q.QueryRow(ctx, `SELECT `+cols+` FROM scales WHERE id = $1`, id).
		Scan(&s.ID, &s.Value, &s.Ratio, &s.Color)
	if err != nil {
		return models.Scale{}, db.MapPgError(fmt.Errorf("scale get: %w", err))
	}
	return s, nil
}

func (r *ScaleRepository) Create(ctx context.Context, value string, ratio int, color string) (models.Scale, error) {
	var s models.Scale
	err := r.q.QueryRow(ctx,
		`INSERT INTO scales (value, ratio, color) VALUES ($1, $2, $3) RETURNING `+cols,
		value, ratio, color,
	).Scan(&s.ID, &s.Value, &s.Ratio, &s.Color)
	if err != nil {
		return models.Scale{}, db.MapPgError(fmt.Errorf("scale create: %w", err))
	}
	return s, nil
}

func (r *ScaleRepository) Update(ctx context.Context, id uuid.UUID, value string, ratio int, color string) (models.Scale, error) {
	var s models.Scale
	err := r.q.QueryRow(ctx,
		`UPDATE scales SET value = $2, ratio = $3, color = $4 WHERE id = $1 RETURNING `+cols,
		id, value, ratio, color,
	).Scan(&s.ID, &s.Value, &s.Ratio, &s.Color)
	if err != nil {
		return models.Scale{}, db.MapPgError(fmt.Errorf("scale update: %w", err))
	}
	return s, nil
}

func (r *ScaleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.q.Exec(ctx, `DELETE FROM scales WHERE id = $1`, id)
	if err != nil {
		return db.MapPgError(fmt.Errorf("scale delete: %w", err))
	}
	if tag.RowsAffected() == 0 {
		return db.MapPgError(fmt.Errorf("scale delete: %w", pgx.ErrNoRows))
	}
	return nil
}
