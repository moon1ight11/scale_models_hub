package user_repo

import "scale_models_hub/internal/models"

func (r row) toDomain() models.User {
	return models.User{
		ID:           r.ID,
		Username:     r.Username,
		Phone:        r.Phone,
		City:         r.City,
		PasswordHash: r.PasswordHash,
		Role:         models.Role(r.Role),
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}
}

func scan(s interface{ Scan(...any) error }) (row, error) {
	var x row
	err := s.Scan(&x.ID, &x.Username, &x.Phone, &x.City,
		&x.PasswordHash, &x.Role, &x.CreatedAt, &x.UpdatedAt)
	return x, err
}
