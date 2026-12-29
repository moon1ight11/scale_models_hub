package subcategory_repo

import "scale_models_hub/internal/models"

func scan(s interface{ Scan(...any) error }) (models.Subcategory, error) {
	var x models.Subcategory
	err := s.Scan(&x.ID, &x.CategoryID, &x.Name, &x.Slug, &x.CreatedAt)
	return x, err
}
