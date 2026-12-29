package model_repo

import "scale_models_hub/internal/repos/db"

type ModelRepository struct {
	q db.Querier
}

func NewModelRepository(q db.Querier) *ModelRepository {
	return &ModelRepository{q: q}
}
