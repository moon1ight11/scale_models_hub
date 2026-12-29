package brand_repo

import "scale_models_hub/internal/models"

func scan(s interface{ Scan(...any) error }) (models.Brand, error) {
	var x models.Brand
	err := s.Scan(&x.ID, &x.CategoryID, &x.Name, &x.Country)
	return x, err
}
