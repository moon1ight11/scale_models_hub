package admin_handlers

import "github.com/google/uuid"

type categoryRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type subcategoryRequest struct {
	CategoryID uuid.UUID `json:"category_id"`
	Name       string    `json:"name"`
	Slug       string    `json:"slug"`
}

type parameterRequest struct {
	SubcategoryID uuid.UUID `json:"subcategory_id"`
	Name          string    `json:"name"`
	Type          string    `json:"type"`
	Options       []string  `json:"options"`
	Unit          *string   `json:"unit"`
	IsFilterable  *bool     `json:"is_filterable"`
	IsRequired    *bool     `json:"is_required"`
	SortOrder     *int      `json:"sort_order"`
}

type manufacturerRequest struct {
	CategoryID uuid.UUID `json:"category_id"`
	Name       string    `json:"name"`
	Country    *string   `json:"country"`
}

type marqueRequest struct {
	CategoryID uuid.UUID `json:"category_id"`
	Name       string    `json:"name"`
}

type scaleRequest struct {
	Value string `json:"value"`
	Color string `json:"color"`
}
