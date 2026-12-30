package model_repo

import (
	"scale_models_hub/internal/models"

	"github.com/google/uuid"
)

type CreateInput struct {
	UserID         uuid.UUID
	CategoryID     uuid.UUID
	SubcategoryID  uuid.UUID
	ManufacturerID uuid.UUID
	MarqueID       *uuid.UUID
	ScaleID        uuid.UUID
	Name           string
	Description    *string
	Parameters     map[string]any
}

type UpdateInput struct {
	CategoryID     *uuid.UUID
	SubcategoryID  *uuid.UUID
	ManufacturerID *uuid.UUID
	MarqueID       *uuid.UUID
	MarqueSet      bool // true — применить MarqueID (даже если nil → очистка)
	ScaleID        *uuid.UUID
	Name           *string
	Description    *string // указатель на "" → очистить (NULL)
	Parameters     map[string]any
}

type Range struct {
	From *float64
	To   *float64
}

type ListFilter struct {
	UserID         *uuid.UUID
	CategoryID     *uuid.UUID
	SubcategoryID  *uuid.UUID
	ManufacturerID *uuid.UUID
	MarqueID       *uuid.UUID
	ScaleID        *uuid.UUID
	Search         string
	ParamsExact    map[string]any   // param_id (uuid-строка) -> string | bool
	ParamsRange    map[string]Range // param_id -> {From, To}
	Sort           string
	Page           int // 1-based
	Limit          int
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

	CategoryID   uuid.UUID
	CategoryName string
	CategorySlug string

	SubcategoryID   uuid.UUID
	SubcategoryName string
	SubcategorySlug string

	ManufacturerID      uuid.UUID
	ManufacturerName    string
	ManufacturerCountry *string

	MarqueID   *uuid.UUID
	MarqueName *string

	ScaleID    uuid.UUID
	ScaleValue string
	ScaleRatio int
	ScaleColor string

	OwnerID       uuid.UUID
	OwnerUsername string
	OwnerCity     *string

	Images []models.ModelImage
}
