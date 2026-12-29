package model_repo

import (
	"encoding/json"
	"fmt"
	"strings"
)

func scanModelWithRefs(s interface{ Scan(...any) error }) (ModelWithRefs, error) {
	var (
		x           ModelWithRefs
		paramsBytes []byte
	)
	err := s.Scan(
		&x.Model.ID, &x.Model.UserID, &x.Model.CategoryID, &x.Model.SubcategoryID,
		&x.Model.BrandID, &x.Model.ScaleID,
		&x.Model.Name, &x.Model.Description, &paramsBytes,
		&x.Model.CreatedAt, &x.Model.UpdatedAt,

		&x.CategoryID, &x.CategoryName, &x.CategorySlug,

		&x.SubcategoryID, &x.SubcategoryName, &x.SubcategorySlug,

		&x.BrandID, &x.BrandName, &x.BrandCountry,

		&x.ScaleID, &x.ScaleValue,

		&x.OwnerID, &x.OwnerUsername, &x.OwnerCity,
	)
	if err != nil {
		return ModelWithRefs{}, err
	}
	if paramsBytes != nil {
		var p map[string]any
		if err := json.Unmarshal(paramsBytes, &p); err != nil {
			return ModelWithRefs{}, fmt.Errorf("decode parameters: %w", err)
		}
		x.Model.Parameters = p
	} else {
		x.Model.Parameters = map[string]any{}
	}
	return x, nil
}

func buildWhere(f ListFilter) (string, []any) {
	var conds []string
	var args []any

	add := func(cond string, val any) {
		args = append(args, val)
		conds = append(conds, fmt.Sprintf(cond, len(args)))
	}

	if f.UserID != nil {
		add("m.user_id = $%d", *f.UserID)
	}
	if f.CategoryID != nil {
		add("m.category_id = $%d", *f.CategoryID)
	}
	if f.SubcategoryID != nil {
		add("m.subcategory_id = $%d", *f.SubcategoryID)
	}
	if f.BrandID != nil {
		add("m.brand_id = $%d", *f.BrandID)
	}
	if f.ScaleID != nil {
		add("m.scale_id = $%d", *f.ScaleID)
	}
	if f.Search != "" {
		add("m.name ILIKE '%%' || $%d || '%%'", f.Search)
	}

	for pid, val := range f.ParamsExact {
		obj := map[string]any{fmt.Sprintf("%d", pid): val}
		b, err := json.Marshal(obj)
		if err != nil {
			continue
		}
		add("m.parameters @> $%d::jsonb", b)
	}

	for pid, rng := range f.ParamsRange {
		key := fmt.Sprintf("%d", pid)
		if rng.From != nil {
			args = append(args, key, *rng.From)
			n := len(args)
			conds = append(conds, fmt.Sprintf(
				"(m.parameters ->> $%d::text)::numeric >= $%d", n-1, n))
		}
		if rng.To != nil {
			args = append(args, key, *rng.To)
			n := len(args)
			conds = append(conds, fmt.Sprintf(
				"(m.parameters ->> $%d::text)::numeric <= $%d", n-1, n))
		}
	}

	if len(conds) == 0 {
		return "", args
	}
	return "WHERE " + strings.Join(conds, " AND "), args
}
