package parameter_repo

import (
	"encoding/json"
	"fmt"
	"scale_models_hub/internal/models"
)

func scan(s interface{ Scan(...any) error }) (models.ParameterDef, error) {
	var (
		x       models.ParameterDef
		typ     string
		options []byte
	)
	if err := s.Scan(&x.ID, &x.SubcategoryID, &x.Name, &typ, &options,
		&x.Unit, &x.IsFilterable, &x.IsRequired, &x.SortOrder); err != nil {
		return models.ParameterDef{}, err
	}
	x.Type = models.ParamType(typ)
	if options != nil {
		var arr []string
		if err := json.Unmarshal(options, &arr); err != nil {
			return models.ParameterDef{}, fmt.Errorf("decode options: %w", err)
		}
		x.Options = arr
	}
	return x, nil
}

func typePtr(t *models.ParamType) *string {
	if t == nil {
		return nil
	}
	s := string(*t)
	return &s
}
