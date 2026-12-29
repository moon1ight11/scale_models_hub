package model_repo

import (
	"scale_models_hub/internal/models"
)

type CreateInput struct {
	UserID        int64
	CategoryID    int64
	SubcategoryID int64
	BrandID       int64
	ScaleID       int64
	Name          string
	Description   *string
	Parameters    map[string]any
}

type UpdateInput struct {
	CategoryID    *int64
	SubcategoryID *int64
	BrandID       *int64
	ScaleID       *int64
	Name          *string
	Description   *string // указатель на "" → очистить (NULL)
	Parameters    map[string]any
}

type Range struct {
	From *float64
	To   *float64
}

type ListFilter struct {
	UserID        *int64
	CategoryID    *int64
	SubcategoryID *int64
	BrandID       *int64
	ScaleID       *int64
	Search        string
	ParamsExact   map[int64]any   // param_id -> string | bool
	ParamsRange   map[int64]Range // param_id -> {From, To}
	Sort          string
	Page          int // 1-based
	Limit         int
}

var sortSQL = map[string]string{
	SortCreatedAtDesc: "m.created_at DESC, m.id DESC",
	SortCreatedAtAsc:  "m.created_at ASC, m.id ASC",
	SortNameAsc:       "m.name ASC, m.id ASC",
	SortNameDesc:      "m.name DESC, m.id DESC",
	SortUpdatedAtDesc: "m.updated_at DESC, m.id DESC",
	SortUpdatedAtAsc:  "m.updated_at ASC, m.id ASC",
}

type ModelWithRefs struct {
	Model models.Model

	CategoryID   int64
	CategoryName string
	CategorySlug string

	SubcategoryID   int64
	SubcategoryName string
	SubcategorySlug string

	BrandID      int64
	BrandName    string
	BrandCountry *string

	ScaleID    int64
	ScaleValue string

	OwnerID       int64
	OwnerUsername string
	OwnerCity     *string

	Images []models.ModelImage
}
