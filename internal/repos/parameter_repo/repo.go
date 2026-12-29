package parameter_repo

import "scale_models_hub/internal/repos/db"

type ParametersRepository struct {
	q db.Querier
}

func NewParametersRepository(q db.Querier) *ParametersRepository {
	return &ParametersRepository{q: q}
}
