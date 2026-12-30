package model_service

import (
	"scale_models_hub/internal/repos/manufacturer_repo"
	"scale_models_hub/internal/repos/marque_repo"
	"scale_models_hub/internal/repos/model_image_repo"
	"scale_models_hub/internal/repos/model_repo"
	"scale_models_hub/internal/repos/parameter_repo"
	"scale_models_hub/internal/repos/subcategory_repo"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	UploadDir string
	MaxImages int
}

type ModelService struct {
	pool          *pgxpool.Pool
	models        *model_repo.ModelRepository
	images        *model_image_repo.ModelImageRepository
	params        *parameter_repo.ParametersRepository
	subcats       *subcategory_repo.SubcatRepository
	manufacturers *manufacturer_repo.ManufacturerRepository
	marques       *marque_repo.MarqueRepository
	uploadDir     string
	maxImages     int
}

func NewModelService(
	pool *pgxpool.Pool,
	models *model_repo.ModelRepository,
	images *model_image_repo.ModelImageRepository,
	params *parameter_repo.ParametersRepository,
	subcats *subcategory_repo.SubcatRepository,
	manufacturers *manufacturer_repo.ManufacturerRepository,
	marques *marque_repo.MarqueRepository,
	cfg Config,
) *ModelService {
	return &ModelService{
		pool:          pool,
		models:        models,
		images:        images,
		params:        params,
		subcats:       subcats,
		manufacturers: manufacturers,
		marques:       marques,
		uploadDir:     cfg.UploadDir,
		maxImages:     cfg.MaxImages,
	}
}
