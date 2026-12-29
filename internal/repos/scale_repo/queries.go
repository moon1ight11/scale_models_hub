package scale_repo

import (
	"context"
	"fmt"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/db"

	"github.com/jackc/pgx/v5"
)

func (r *ScaleRepository) List(ctx context.Context) ([]models.Scale, error) {
	rows, err := r.q.Query(ctx, `SELECT id, value FROM scales ORDER BY value`)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("scale list: %w", err))
	}
	defer rows.Close()

	var out []models.Scale
	for rows.Next() {
		var s models.Scale
		if err := rows.Scan(&s.ID, &s.Value); err != nil {
			return nil, fmt.Errorf("scale list scan: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *ScaleRepository) GetByID(ctx context.Context, id int64) (models.Scale, error) {
	var s models.Scale
	err := r.q.QueryRow(ctx, `SELECT id, value FROM scales WHERE id = $1`, id).Scan(&s.ID, &s.Value)
	if err != nil {
		return models.Scale{}, db.MapPgError(fmt.Errorf("scale get: %w", err))
	}
	return s, nil
}

func (r *ScaleRepository) Create(ctx context.Context, value string) (models.Scale, error) {
	var s models.Scale
	err := r.q.QueryRow(ctx,
		`INSERT INTO scales (value) VALUES ($1) RETURNING id, value`, value,
	).Scan(&s.ID, &s.Value)
	if err != nil {
		return models.Scale{}, db.MapPgError(fmt.Errorf("scale create: %w", err))
	}
	return s, nil
}

func (r *ScaleRepository) Update(ctx context.Context, id int64, value string) (models.Scale, error) {
	var s models.Scale
	err := r.q.QueryRow(ctx,
		`UPDATE scales SET value = $2 WHERE id = $1 RETURNING id, value`, id, value,
	).Scan(&s.ID, &s.Value)
	if err != nil {
		return models.Scale{}, db.MapPgError(fmt.Errorf("scale update: %w", err))
	}
	return s, nil
}

func (r *ScaleRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.q.Exec(ctx, `DELETE FROM scales WHERE id = $1`, id)
	if err != nil {
		return db.MapPgError(fmt.Errorf("scale delete: %w", err))
	}
	if tag.RowsAffected() == 0 {
		return db.MapPgError(fmt.Errorf("scale delete: %w", pgx.ErrNoRows))
	}
	return nil
}
