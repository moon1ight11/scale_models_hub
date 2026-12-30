package models_handlers

type modelRequest struct {
	CategoryID    int64          `json:"category_id"`
	SubcategoryID int64          `json:"subcategory_id"`
	BrandID       int64          `json:"brand_id"`
	ScaleID       int64          `json:"scale_id"`
	Name          string         `json:"name"`
	Description   *string        `json:"description"`
	Parameters    map[string]any `json:"parameters"`
}
