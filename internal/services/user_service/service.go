package user_service

import (
	"scale_models_hub/internal/repos/user_repo"
)

type UserService struct {
	users *user_repo.UserRepository
}

func NewUserService(users *user_repo.UserRepository) *UserService {
	return &UserService{users: users}
}
