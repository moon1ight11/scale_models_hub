package model_image_repo

import "scale_models_hub/internal/models"

func scan(s interface{ Scan(...any) error }) (models.ModelImage, error) {
	var x models.ModelImage
	err := s.Scan(&x.ID, &x.ModelID, &x.FilePath, &x.SortOrder, &x.CreatedAt)
	return x, err
}
