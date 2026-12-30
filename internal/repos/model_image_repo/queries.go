package model_image_repo

import (
	"context"
	"fmt"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/db"

	"github.com/google/uuid"
)

func (r *ModelImageRepository) ListByModelID(ctx context.Context, modelID uuid.UUID) ([]models.ModelImage, error) {
	rows, err := r.q.Query(ctx,
		`SELECT `+cols+` FROM model_images WHERE model_id = $1 ORDER BY sort_order, id`,
		modelID)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("image list: %w", err))
	}
	defer rows.Close()

	var out []models.ModelImage
	for rows.Next() {
		x, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("image list scan: %w", err)
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *ModelImageRepository) GetByID(ctx context.Context, id uuid.UUID) (models.ModelImage, error) {
	x, err := scan(r.q.QueryRow(ctx, `SELECT `+cols+` FROM model_images WHERE id = $1`, id))
	if err != nil {
		return models.ModelImage{}, db.MapPgError(fmt.Errorf("image get: %w", err))
	}
	return x, nil
}

func (r *ModelImageRepository) CountByModelID(ctx context.Context, modelID uuid.UUID) (int64, error) {
	var n int64
	err := r.q.QueryRow(ctx,
		`SELECT COUNT(*) FROM model_images WHERE model_id = $1`, modelID,
	).Scan(&n)
	if err != nil {
		return 0, db.MapPgError(fmt.Errorf("image count: %w", err))
	}
	return n, nil
}

func (r *ModelImageRepository) NextSortOrder(ctx context.Context, modelID uuid.UUID) (int, error) {
	var n *int
	err := r.q.QueryRow(ctx,
		`SELECT MAX(sort_order) FROM model_images WHERE model_id = $1`, modelID,
	).Scan(&n)
	if err != nil {
		return 0, db.MapPgError(fmt.Errorf("image next sort order: %w", err))
	}
	if n == nil {
		return 0, nil
	}
	return *n + 1, nil
}

func (r *ModelImageRepository) Create(ctx context.Context, modelID uuid.UUID, filePath string, sortOrder int) (models.ModelImage, error) {
	x, err := scan(r.q.QueryRow(ctx,
		`INSERT INTO model_images (model_id, file_path, sort_order)
         VALUES ($1, $2, $3) RETURNING `+cols,
		modelID, filePath, sortOrder))
	if err != nil {
		return models.ModelImage{}, db.MapPgError(fmt.Errorf("image create: %w", err))
	}
	return x, nil
}

func (r *ModelImageRepository) Delete(ctx context.Context, id uuid.UUID) (string, error) {
	var filePath string
	err := r.q.QueryRow(ctx,
		`DELETE FROM model_images WHERE id = $1 RETURNING file_path`, id,
	).Scan(&filePath)
	if err != nil {
		return "", db.MapPgError(fmt.Errorf("image delete: %w", err))
	}
	return filePath, nil
}

func (r *ModelImageRepository) ListPathsByModelID(ctx context.Context, modelID uuid.UUID) ([]string, error) {
	rows, err := r.q.Query(ctx,
		`SELECT file_path FROM model_images WHERE model_id = $1`, modelID)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("image list paths: %w", err))
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, fmt.Errorf("image list paths scan: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *ModelImageRepository) DeleteByModelID(ctx context.Context, modelID uuid.UUID) ([]string, error) {
	rows, err := r.q.Query(ctx,
		`DELETE FROM model_images WHERE model_id = $1 RETURNING file_path`, modelID)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("image delete by model: %w", err))
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, fmt.Errorf("image delete by model scan: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
