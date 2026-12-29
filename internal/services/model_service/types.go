package model_service

type CreateInput struct {
	UserID        int64
	CategoryID    int64
	SubcategoryID int64
	BrandID       int64
	ScaleID       int64
	Name          string
	Description   *string
	Parameters    map[string]any // ключи — строковые id parameter_def (как в БД)
}

type UpdateInput struct {
	CategoryID    *int64
	SubcategoryID *int64
	BrandID       *int64
	ScaleID       *int64
	Name          *string
	Description   *string // nil = не менять; "" = очистить; иначе значение
	Parameters    map[string]any
}
