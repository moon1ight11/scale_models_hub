package models_handlers

import "github.com/google/uuid"

type modelRequest struct {
	CategoryID     uuid.UUID      `json:"category_id"`
	SubcategoryID  uuid.UUID      `json:"subcategory_id"`
	ManufacturerID uuid.UUID      `json:"manufacturer_id"`
	MarqueID       *uuid.UUID     `json:"marque_id"`
	ScaleID        uuid.UUID      `json:"scale_id"`
	Name           string         `json:"name"`
	Description    *string        `json:"description"`
	Parameters     map[string]any `json:"parameters"`
}
