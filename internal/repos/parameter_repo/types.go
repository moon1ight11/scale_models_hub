package parameter_repo

import (
	"scale_models_hub/internal/models"

	"github.com/google/uuid"
)

type CreateInput struct {
	SubcategoryID uuid.UUID
	Name          string
	Type          models.ParamType
	Options       []string
	Unit          *string
	IsFilterable  bool
	IsRequired    bool
	SortOrder     int
}

type UpdateInput struct {
	SubcategoryID *uuid.UUID
	Name          *string
	Type          *models.ParamType
	Options       *[]string // nil — не менять; пустой слайс — очистить
	Unit          *string
	UnitSet       bool // явный флаг: true — применить Unit (даже если nil → очистка)
	IsFilterable  *bool
	IsRequired    *bool
	SortOrder     *int
}
