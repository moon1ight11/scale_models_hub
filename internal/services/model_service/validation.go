package model_service

import (
	"context"
	"errors"
	"fmt"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/models"
)

func (s *ModelService) validateRefs(ctx context.Context, categoryID, subcategoryID, brandID, scaleID int64) error {
	if categoryID <= 0 || subcategoryID <= 0 || brandID <= 0 || scaleID <= 0 {
		return apperr.Validation("обязательные поля: category_id, subcategory_id, brand_id, scale_id",
			map[string]any{
				"category_id":    categoryID <= 0,
				"subcategory_id": subcategoryID <= 0,
				"brand_id":       brandID <= 0,
				"scale_id":       scaleID <= 0,
			})
	}

	sub, err := s.subcats.GetByID(ctx, subcategoryID)
	if err != nil {
		return apperr.Validation("подкатегория не найдена",
			map[string]any{"subcategory_id": "not_found"})
	}
	if sub.CategoryID != categoryID {
		return apperr.Validation("подкатегория не принадлежит категории",
			map[string]any{"subcategory_id": "category_mismatch"})
	}

	brand, err := s.brands.GetByID(ctx, brandID)
	if err != nil {
		return apperr.Validation("марка не найдена",
			map[string]any{"brand_id": "not_found"})
	}
	if brand.CategoryID != categoryID {
		return apperr.Validation("марка не принадлежит категории",
			map[string]any{"brand_id": "category_mismatch"})
	}

	return nil
}

func validateParameters(defs []models.ParameterDef, params map[string]any) (map[string]any, error) {
	if params == nil {
		params = map[string]any{}
	}

	details := map[string]any{}
	for _, d := range defs {
		key := fmt.Sprintf("%d", d.ID)
		v, ok := params[key]
		if !ok {
			if d.IsRequired {
				details[key] = "required"
			}
			continue
		}
		if err := validateOne(d, v); err != nil {
			var appErr *apperr.AppError
			if errors.As(err, &appErr) {
				details[key] = appErr.Details
			} else {
				details[key] = "invalid"
			}
		}
	}
	if len(details) > 0 {
		return nil, apperr.Validation("ошибка валидации параметров", details)
	}

	known := make(map[string]struct{}, len(defs))
	for _, d := range defs {
		known[fmt.Sprintf("%d", d.ID)] = struct{}{}
	}
	extra := map[string]any{}
	for k := range params {
		if _, ok := known[k]; !ok {
			extra[k] = "unknown_parameter"
		}
	}
	if len(extra) > 0 {
		return nil, apperr.Validation("неизвестные параметры", extra)
	}

	out := make(map[string]any, len(defs))
	for _, d := range defs {
		key := fmt.Sprintf("%d", d.ID)
		v, ok := params[key]
		if !ok {
			continue
		}
		out[key] = normalizeValue(d, v)
	}
	return out, nil
}

func validateOne(d models.ParameterDef, v any) error {
	switch d.Type {
	case models.ParamString:
		s, ok := v.(string)
		if !ok {
			return apperr.Validation("ожидается строка", map[string]any{"type": "string"})
		}
		if len(s) < 1 || len(s) > 500 {
			return apperr.Validation("строка: от 1 до 500 символов", map[string]any{"length": "1-500"})
		}
		return nil
	case models.ParamNumber:
		if !isNumber(v) {
			return apperr.Validation("ожидается число", map[string]any{"type": "number"})
		}
		return nil
	case models.ParamBool:
		if _, ok := v.(bool); !ok {
			return apperr.Validation("ожидается true/false", map[string]any{"type": "bool"})
		}
		return nil
	case models.ParamEnum:
		s, ok := v.(string)
		if !ok {
			return apperr.Validation("ожидается строка из options", map[string]any{"type": "enum"})
		}
		for _, opt := range d.Options {
			if opt == s {
				return nil
			}
		}
		return apperr.Validation("значение не входит в options",
			map[string]any{"enum": "not_in_options"})
	}
	return apperr.Validation("неизвестный тип параметра", nil)
}

func isNumber(v any) bool {
	switch v.(type) {
	case float64, float32, int, int64, int32:
		return true
	}
	return false
}

func normalizeValue(d models.ParameterDef, v any) any {
	switch d.Type {
	case models.ParamNumber:
		switch x := v.(type) {
		case float64:
			return x
		case int:
			return float64(x)
		case int64:
			return float64(x)
		}
	}
	return v
}
