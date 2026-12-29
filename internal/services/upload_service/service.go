package upload_service

import (
	"scale_models_hub/internal/config"
	"scale_models_hub/internal/repos/model_image_repo"
	"scale_models_hub/internal/repos/model_repo"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UploadService struct {
	pool   *pgxpool.Pool
	images *model_image_repo.ModelImageRepository
	models *model_repo.ModelRepository
	cfg    config.Config
}

func NewUploadService(
	pool *pgxpool.Pool,
	images *model_image_repo.ModelImageRepository,
	models *model_repo.ModelRepository,
	cfg config.Config,
) *UploadService {
	if cfg.MaxImagesPerModel <= 0 {
		cfg.MaxImagesPerModel = 5
	}
	if cfg.MaxUploadSizeMB <= 0 {
		cfg.MaxUploadSizeMB = 5 * 1024 * 1024
	}
	return &UploadService{
		pool:   pool,
		images: images,
		models: models,
		cfg:    cfg,
	}
}
