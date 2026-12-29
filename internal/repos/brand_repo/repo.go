package brand_repo

import "scale_models_hub/internal/repos/db"

type BrandRepository struct {
	q db.Querier
}

func NewBrandRepository(q db.Querier) *BrandRepository {
	return &BrandRepository{q: q}
}
