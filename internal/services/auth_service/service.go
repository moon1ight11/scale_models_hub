package auth_service

import "scale_models_hub/internal/repos/user_repo"

type AuthService struct {
	users     *user_repo.UserRepository
	jwtSecret []byte
}

func NewAuthService(users *user_repo.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{
		users:     users,
		jwtSecret: []byte(jwtSecret),
	}
}
