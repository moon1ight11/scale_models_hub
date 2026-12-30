package marque_repo

import "scale_models_hub/internal/repos/db"

type MarqueRepository struct {
	q db.Querier
}

func NewMarqueRepository(q db.Querier) *MarqueRepository {
	return &MarqueRepository{q: q}
}
