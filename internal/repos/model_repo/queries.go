package model_repo

import (
	"context"
	"encoding/json"
	"fmt"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *ModelRepository) List(ctx context.Context, f ListFilter) ([]ModelWithRefs, int64, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 {
		f.Limit = 10
	}

	whereSQL, args := buildWhere(f)

	countSQL := `SELECT COUNT(*) FROM models m ` + whereSQL
	var total int64
	if err := r.q.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, db.MapPgError(fmt.Errorf("model list count: %w", err))
	}
	if total == 0 {
		return []ModelWithRefs{}, 0, nil
	}

	orderSQL, ok := sortSQL[f.Sort]
	if !ok {
		orderSQL = sortSQL[SortCreatedAtDesc]
	}

	args = append(args, f.Limit, (f.Page-1)*f.Limit)
	limitN := len(args) - 1
	offsetN := len(args)

	listSQL := baseSelect + " " + whereSQL +
		" ORDER BY " + orderSQL +
		fmt.Sprintf(" LIMIT $%d OFFSET $%d", limitN, offsetN)

	rows, err := r.q.Query(ctx, listSQL, args...)
	if err != nil {
		return nil, 0, db.MapPgError(fmt.Errorf("model list: %w", err))
	}
	defer rows.Close()

	var items []ModelWithRefs
	ids := make([]uuid.UUID, 0)
	for rows.Next() {
		x, err := scanModelWithRefs(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("model list scan: %w", err)
		}
		items = append(items, x)
		ids = append(ids, x.Model.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("model list rows: %w", err)
	}

	if len(ids) > 0 {
		imgs, err := r.listImagesByModelIDs(ctx, ids)
		if err != nil {
			return nil, 0, err
		}
		byModel := make(map[uuid.UUID][]models.ModelImage, len(ids))
		for _, im := range imgs {
			byModel[im.ModelID] = append(byModel[im.ModelID], im)
		}
		for i := range items {
			items[i].Images = byModel[items[i].Model.ID]
		}
	}

	return items, total, nil
}

func (r *ModelRepository) GetByID(ctx context.Context, id uuid.UUID) (ModelWithRefs, error) {
	sql := baseSelect + ` WHERE m.id = $1`
	x, err := scanModelWithRefs(r.q.QueryRow(ctx, sql, id))
	if err != nil {
		return ModelWithRefs{}, db.MapPgError(fmt.Errorf("model get: %w", err))
	}

	imgs, err := r.listImagesByModelIDs(ctx, []uuid.UUID{id})
	if err != nil {
		return ModelWithRefs{}, err
	}
	x.Images = imgs
	return x, nil
}

func (r *ModelRepository) Create(ctx context.Context, in CreateInput) (models.Model, error) {
	params := in.Parameters
	if params == nil {
		params = map[string]any{}
	}
	paramsBytes, err := json.Marshal(params)
	if err != nil {
		return models.Model{}, fmt.Errorf("encode parameters: %w", err)
	}

	const q = `
        INSERT INTO models
            (user_id, category_id, subcategory_id, manufacturer_id, marque_id, scale_id,
             name, description, parameters)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        RETURNING id, user_id, category_id, subcategory_id, manufacturer_id, marque_id, scale_id,
                  name, description, parameters, created_at, updated_at`

	var (
		m            models.Model
		paramsBytes2 []byte
	)
	err = r.q.QueryRow(ctx, q,
		in.UserID, in.CategoryID, in.SubcategoryID, in.ManufacturerID, in.MarqueID, in.ScaleID,
		in.Name, in.Description, paramsBytes,
	).Scan(
		&m.ID, &m.UserID, &m.CategoryID, &m.SubcategoryID, &m.ManufacturerID, &m.MarqueID, &m.ScaleID,
		&m.Name, &m.Description, &paramsBytes2, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return models.Model{}, db.MapPgError(fmt.Errorf("model create: %w", err))
	}
	if paramsBytes2 != nil {
		_ = json.Unmarshal(paramsBytes2, &m.Parameters)
	}
	if m.Parameters == nil {
		m.Parameters = map[string]any{}
	}
	return m, nil
}

func (r *ModelRepository) Update(ctx context.Context, id uuid.UUID, in UpdateInput) (models.Model, error) {
	var paramsBytes any
	if in.Parameters != nil {
		b, err := json.Marshal(in.Parameters)
		if err != nil {
			return models.Model{}, fmt.Errorf("encode parameters: %w", err)
		}
		paramsBytes = b
	}

	// description: nil = не менять; указатель на "" → NULL; иначе значение.
	descSet := in.Description != nil
	var descVal *string
	if descSet && *in.Description != "" {
		descVal = in.Description
	}

	const q = `
        UPDATE models
        SET category_id     = COALESCE($2, category_id),
            subcategory_id  = COALESCE($3, subcategory_id),
            manufacturer_id = COALESCE($4, manufacturer_id),
            marque_id       = CASE WHEN $5::boolean THEN $6 ELSE marque_id END,
            scale_id        = COALESCE($7, scale_id),
            name            = COALESCE($8, name),
            description     = CASE WHEN $9::boolean THEN $10 ELSE description END,
            parameters      = CASE WHEN $11::boolean THEN $12::jsonb ELSE parameters END
        WHERE id = $1
        RETURNING id, user_id, category_id, subcategory_id, manufacturer_id, marque_id, scale_id,
                  name, description, parameters, created_at, updated_at`

	var (
		m            models.Model
		paramsBytes2 []byte
	)
	err := r.q.QueryRow(ctx, q, id,
		in.CategoryID, in.SubcategoryID, in.ManufacturerID,
		in.MarqueSet, in.MarqueID,
		in.ScaleID, in.Name,
		descSet, descVal,
		in.Parameters != nil, paramsBytes,
	).Scan(
		&m.ID, &m.UserID, &m.CategoryID, &m.SubcategoryID, &m.ManufacturerID, &m.MarqueID, &m.ScaleID,
		&m.Name, &m.Description, &paramsBytes2, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return models.Model{}, db.MapPgError(fmt.Errorf("model update: %w", err))
	}
	if paramsBytes2 != nil {
		_ = json.Unmarshal(paramsBytes2, &m.Parameters)
	}
	if m.Parameters == nil {
		m.Parameters = map[string]any{}
	}
	return m, nil
}

func (r *ModelRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.q.Exec(ctx, `DELETE FROM models WHERE id = $1`, id)
	if err != nil {
		return db.MapPgError(fmt.Errorf("model delete: %w", err))
	}
	if tag.RowsAffected() == 0 {
		return db.MapPgError(fmt.Errorf("model delete: %w", pgx.ErrNoRows))
	}
	return nil
}

func (r *ModelRepository) ExistsByID(ctx context.Context, id uuid.UUID) (bool, error) {
	var exists bool
	err := r.q.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM models WHERE id = $1)`, id,
	).Scan(&exists)
	if err != nil {
		return false, db.MapPgError(fmt.Errorf("model exists: %w", err))
	}
	return exists, nil
}

func (r *ModelRepository) GetOwnerID(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	var uid uuid.UUID
	err := r.q.QueryRow(ctx,
		`SELECT user_id FROM models WHERE id = $1`, id,
	).Scan(&uid)
	if err != nil {
		return uuid.Nil, db.MapPgError(fmt.Errorf("model owner: %w", err))
	}
	return uid, nil
}

func (r *ModelRepository) RemoveParameterKey(ctx context.Context, subcategoryID uuid.UUID, key string) (int64, error) {
	const q = `
        UPDATE models
        SET parameters = parameters - $2::text
        WHERE subcategory_id = $1
          AND parameters ? $2::text`
	tag, err := r.q.Exec(ctx, q, subcategoryID, key)
	if err != nil {
		return 0, db.MapPgError(fmt.Errorf("model remove param key: %w", err))
	}
	return tag.RowsAffected(), nil
}

func (r *ModelRepository) CountImagesByModelID(ctx context.Context, modelID uuid.UUID) (int64, error) {
	var n int64
	err := r.q.QueryRow(ctx,
		`SELECT COUNT(*) FROM model_images WHERE model_id = $1`, modelID,
	).Scan(&n)
	if err != nil {
		return 0, db.MapPgError(fmt.Errorf("model count images: %w", err))
	}
	return n, nil
}

func (r *ModelRepository) listImagesByModelIDs(ctx context.Context, ids []uuid.UUID) ([]models.ModelImage, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := r.q.Query(ctx, `
        SELECT id, model_id, file_path, sort_order, created_at
        FROM model_images
        WHERE model_id = ANY($1)
        ORDER BY model_id, sort_order, id`, ids)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("model list images: %w", err))
	}
	defer rows.Close()

	var out []models.ModelImage
	for rows.Next() {
		var im models.ModelImage
		if err := rows.Scan(&im.ID, &im.ModelID, &im.FilePath, &im.SortOrder, &im.CreatedAt); err != nil {
			return nil, fmt.Errorf("model list images scan: %w", err)
		}
		out = append(out, im)
	}
	return out, rows.Err()
}

func (r *ModelRepository) CountModelsWithParameterKey(ctx context.Context, key string) (int64, error) {
	var n int64
	err := r.q.QueryRow(ctx,
		`SELECT COUNT(*) FROM models WHERE parameters ? $1::text`, key,
	).Scan(&n)
	if err != nil {
		return 0, db.MapPgError(fmt.Errorf("model count by param key: %w", err))
	}
	return n, nil
}
