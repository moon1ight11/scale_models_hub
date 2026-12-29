package model_image_repo

import "scale_models_hub/internal/repos/db"

type ModelImageRepository struct {
	q db.Querier
}

func NewModelImageRepository(q db.Querier) *ModelImageRepository {
	return &ModelImageRepository{q: q}
}
