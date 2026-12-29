package category_repo

import "scale_models_hub/internal/repos/db"

type CategoryRepository struct{ q db.Querier }

func NewCategoryRepository(q db.Querier) *CategoryRepository {
	return &CategoryRepository{q: q}
}
