package category_repo

import "scale_models_hub/internal/models"

func scan(s interface{ Scan(...any) error }) (models.Category, error) {
	var c models.Category
	err := s.Scan(&c.ID, &c.Name, &c.Slug, &c.CreatedAt)
	return c, err
}
