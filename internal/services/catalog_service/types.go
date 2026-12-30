package catalog_service

import (
	"scale_models_hub/internal/models"

	"github.com/google/uuid"
)

type CategoryInput struct {
	Name string
	Slug string
}

type SubcategoryInput struct {
	CategoryID uuid.UUID
	Name       string
	Slug       string
}

type ParameterInput struct {
	SubcategoryID uuid.UUID
	Name          string
	Type          models.ParamType
	Options       []string
	Unit          *string
	IsFilterable  *bool
	IsRequired    *bool
	SortOrder     *int
}

type ManufacturerInput struct {
	CategoryID uuid.UUID
	Name       string
	Country    *string
}

type MarqueInput struct {
	CategoryID uuid.UUID
	Name       string
}

type ScaleInput struct {
	Value string
	Color string
}
