package model_service

import (
	"scale_models_hub/internal/config"
	"scale_models_hub/internal/repos/brand_repo"
	"scale_models_hub/internal/repos/model_image_repo"
	"scale_models_hub/internal/repos/model_repo"
	"scale_models_hub/internal/repos/parameter_repo"
	"scale_models_hub/internal/repos/subcategory_repo"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ModelService struct {
	pool      *pgxpool.Pool
	models    *model_repo.ModelRepository
	images    *model_image_repo.ModelImageRepository
	params    *parameter_repo.ParametersRepository
	subcats   *subcategory_repo.SubcatRepository
	brands    *brand_repo.BrandRepository
	uploadDir string
	maxImages int
}

func NewModelService(
	pool *pgxpool.Pool,
	models *model_repo.ModelRepository,
	images *model_image_repo.ModelImageRepository,
	params *parameter_repo.ParametersRepository,
	subcats *subcategory_repo.SubcatRepository,
	brands *brand_repo.BrandRepository,
	cfg config.Config,
) *ModelService {
	if cfg.MaxImagesPerModel <= 0 {
		cfg.MaxImagesPerModel = 5
	}
	return &ModelService{
		pool:      pool,
		models:    models,
		images:    images,
		params:    params,
		subcats:   subcats,
		brands:    brands,
		uploadDir: cfg.UploadDir,
		maxImages: cfg.MaxImagesPerModel,
	}
}
