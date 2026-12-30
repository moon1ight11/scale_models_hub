package manufacturer_repo

import "scale_models_hub/internal/repos/db"

type ManufacturerRepository struct {
	q db.Querier
}

func NewManufacturerRepository(q db.Querier) *ManufacturerRepository {
	return &ManufacturerRepository{q: q}
}
