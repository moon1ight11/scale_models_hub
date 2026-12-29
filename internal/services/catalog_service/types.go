package catalog_service

import "scale_models_hub/internal/models"

type CategoryInput struct {
	Name string
	Slug string
}

type SubcategoryInput struct {
	CategoryID int64
	Name       string
	Slug       string
}

type ParameterInput struct {
	SubcategoryID int64
	Name          string
	Type          models.ParamType
	Options       []string
	Unit          *string
	IsFilterable  *bool
	IsRequired    *bool
	SortOrder     *int
}

type BrandInput struct {
	CategoryID int64
	Name       string
	Country    *string
}

type ScaleInput struct {
	Value string
}
