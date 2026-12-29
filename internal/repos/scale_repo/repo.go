package scale_repo

import "scale_models_hub/internal/repos/db"

type ScaleRepository struct {
	q db.Querier
}

func NewScaleRepository(q db.Querier) *ScaleRepository {
	return &ScaleRepository{q: q}
}
