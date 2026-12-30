package marque_repo

import "scale_models_hub/internal/models"

func scan(s interface{ Scan(...any) error }) (models.Marque, error) {
	var x models.Marque
	err := s.Scan(&x.ID, &x.CategoryID, &x.Name)
	return x, err
}
