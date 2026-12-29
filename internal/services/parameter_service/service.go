package parameter_service

import (
	"scale_models_hub/internal/repos/model_repo"
	"scale_models_hub/internal/repos/parameter_repo"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ParameterService struct {
	pool       *pgxpool.Pool
	parameters *parameter_repo.ParametersRepository
	models     *model_repo.ModelRepository
}

func NewParameterService(
	pool *pgxpool.Pool,
	parameters *parameter_repo.ParametersRepository,
	models *model_repo.ModelRepository,
) *ParameterService {
	return &ParameterService{
		pool:       pool,
		parameters: parameters,
		models:     models,
	}
}
