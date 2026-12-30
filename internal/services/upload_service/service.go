package upload_service

import (
	"scale_models_hub/internal/repos/model_image_repo"
	"scale_models_hub/internal/repos/model_repo"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	UploadDir          string
	MaxImagesPerModel  int
	MaxUploadSizeBytes int64
}

type UploadService struct {
	pool   *pgxpool.Pool
	images *model_image_repo.ModelImageRepository
	models *model_repo.ModelRepository
	cfg    Config
}

func NewUploadService(
	pool *pgxpool.Pool,
	images *model_image_repo.ModelImageRepository,
	models *model_repo.ModelRepository,
	cfg Config,
) *UploadService {
	return &UploadService{
		pool:   pool,
		images: images,
		models: models,
		cfg:    cfg,
	}
}
