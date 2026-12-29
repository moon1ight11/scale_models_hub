package subcategory_repo

import "scale_models_hub/internal/repos/db"

type SubcatRepository struct {
	q db.Querier
}

func NewSubcatRepository(q db.Querier) *SubcatRepository {
	return &SubcatRepository{q: q}
}
