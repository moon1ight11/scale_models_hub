package catalog_service

import (
	"errors"
	"regexp"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/models"
)

var colorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func validateParamType(t models.ParamType) error {
	switch t {
	case models.ParamString, models.ParamNumber, models.ParamEnum, models.ParamBool:
		return nil
	}
	return apperr.Validation("type: допустимо string|number|enum|bool",
		map[string]any{"type": "invalid"})
}

func validateOptions(t models.ParamType, opts []string) error {
	if t != models.ParamEnum {
		if len(opts) > 0 {
			return apperr.Validation("options допустимы только для type=enum",
				map[string]any{"options": "not_allowed"})
		}
		return nil
	}
	if len(opts) == 0 {
		return apperr.Validation("options обязателен для type=enum",
			map[string]any{"options": "required"})
	}
	seen := make(map[string]struct{}, len(opts))
	for _, o := range opts {
		if o == "" {
			return apperr.Validation("options: пустое значение",
				map[string]any{"options": "empty"})
		}
		if _, dup := seen[o]; dup {
			return apperr.Validation("options: дубликат значения",
				map[string]any{"options": "duplicate"})
		}
		seen[o] = struct{}{}
	}
	return nil
}

func mapConflict(err error, msg string, details map[string]any) error {
	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		if appErr.Code == apperr.CodeConflict {
			e := apperr.Conflict(msg)
			if details != nil {
				e = e.WithDetails(details)
			}
			e.Err = err
			return e
		}
		return err
	}
	return err
}
