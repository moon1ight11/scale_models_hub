package parameter_repo

import (
	"context"
	"encoding/json"
	"fmt"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *ParametersRepository) ListBySubcategory(ctx context.Context, subcategoryID uuid.UUID) ([]models.ParameterDef, error) {
	rows, err := r.q.Query(ctx,
		`SELECT `+cols+` FROM parameter_defs WHERE subcategory_id = $1 ORDER BY sort_order, id`,
		subcategoryID)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("parameter list: %w", err))
	}
	defer rows.Close()

	var out []models.ParameterDef
	for rows.Next() {
		x, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("parameter list scan: %w", err)
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *ParametersRepository) GetByID(ctx context.Context, id uuid.UUID) (models.ParameterDef, error) {
	x, err := scan(r.q.QueryRow(ctx, `SELECT `+cols+` FROM parameter_defs WHERE id = $1`, id))
	if err != nil {
		return models.ParameterDef{}, db.MapPgError(fmt.Errorf("parameter get: %w", err))
	}
	return x, nil
}

func (r *ParametersRepository) Create(ctx context.Context, in CreateInput) (models.ParameterDef, error) {
	var opts any
	if in.Options != nil {
		b, err := json.Marshal(in.Options)
		if err != nil {
			return models.ParameterDef{}, fmt.Errorf("encode options: %w", err)
		}
		opts = b
	}

	const q = `
        INSERT INTO parameter_defs
            (subcategory_id, name, type, options, unit, is_filterable, is_required, sort_order)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING id, subcategory_id, name, type, options, unit,
                  is_filterable, is_required, sort_order`

	var (
		x       models.ParameterDef
		typ     string
		options []byte
	)
	err := r.q.QueryRow(ctx, q,
		in.SubcategoryID, in.Name, string(in.Type), opts, in.Unit,
		in.IsFilterable, in.IsRequired, in.SortOrder,
	).Scan(&x.ID, &x.SubcategoryID, &x.Name, &typ, &options,
		&x.Unit, &x.IsFilterable, &x.IsRequired, &x.SortOrder)
	if err != nil {
		return models.ParameterDef{}, db.MapPgError(fmt.Errorf("parameter create: %w", err))
	}
	x.Type = models.ParamType(typ)
	if options != nil {
		if err := json.Unmarshal(options, &x.Options); err != nil {
			return models.ParameterDef{}, fmt.Errorf("decode options: %w", err)
		}
	}
	return x, nil
}

func (r *ParametersRepository) Update(ctx context.Context, id uuid.UUID, in UpdateInput) (models.ParameterDef, error) {
	var opts any
	if in.Options != nil {
		b, err := json.Marshal(*in.Options)
		if err != nil {
			return models.ParameterDef{}, fmt.Errorf("encode options: %w", err)
		}
		opts = b
	}

	const q = `
        UPDATE parameter_defs
        SET subcategory_id = COALESCE($2, subcategory_id),
            name           = COALESCE($3, name),
            type           = COALESCE($4, type),
            options        = CASE WHEN $5::boolean THEN $6::jsonb ELSE options END,
            unit           = CASE WHEN $7::boolean THEN $8 ELSE unit END,
            is_filterable  = COALESCE($9, is_filterable),
            is_required    = COALESCE($10, is_required),
            sort_order     = COALESCE($11, sort_order)
        WHERE id = $1
        RETURNING ` + cols

	optsSet := in.Options != nil

	x, err := scan(r.q.QueryRow(ctx, q, id,
		in.SubcategoryID, in.Name, typePtr(in.Type),
		optsSet, opts,
		in.UnitSet, in.Unit,
		in.IsFilterable, in.IsRequired, in.SortOrder))
	if err != nil {
		return models.ParameterDef{}, db.MapPgError(fmt.Errorf("parameter update: %w", err))
	}
	return x, nil
}

func (r *ParametersRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.q.Exec(ctx, `DELETE FROM parameter_defs WHERE id = $1`, id)
	if err != nil {
		return db.MapPgError(fmt.Errorf("parameter delete: %w", err))
	}
	if tag.RowsAffected() == 0 {
		return db.MapPgError(fmt.Errorf("parameter delete: %w", pgx.ErrNoRows))
	}
	return nil
}
