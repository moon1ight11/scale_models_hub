package user_repo

import (
	"scale_models_hub/internal/repos/db"
)

type UserRepository struct {
	q db.Querier
}

func NewUserRepository(q db.Querier) *UserRepository {
	return &UserRepository{q: q}
}
