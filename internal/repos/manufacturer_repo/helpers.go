package manufacturer_repo

import "scale_models_hub/internal/models"

func scan(s interface{ Scan(...any) error }) (models.Manufacturer, error) {
	var x models.Manufacturer
	err := s.Scan(&x.ID, &x.CategoryID, &x.Name, &x.Country)
	return x, err
}
