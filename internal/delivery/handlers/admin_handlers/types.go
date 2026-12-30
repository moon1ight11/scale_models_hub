package admin_handlers

type categoryRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type subcategoryRequest struct {
	CategoryID int64  `json:"category_id"`
	Name       string `json:"name"`
	Slug       string `json:"slug"`
}

type parameterRequest struct {
	SubcategoryID int64    `json:"subcategory_id"`
	Name          string   `json:"name"`
	Type          string   `json:"type"`
	Options       []string `json:"options"`
	Unit          *string  `json:"unit"`
	IsFilterable  *bool    `json:"is_filterable"`
	IsRequired    *bool    `json:"is_required"`
	SortOrder     *int     `json:"sort_order"`
}

type brandRequest struct {
	CategoryID int64   `json:"category_id"`
	Name       string  `json:"name"`
	Country    *string `json:"country"`
}

type scaleRequest struct {
	Value string `json:"value"`
}
