package models_handlers

import (
	"scale_models_hub/internal/services/model_service"
	"scale_models_hub/internal/services/upload_service"
	"scale_models_hub/pkg/logger"
)

type ModelsHandler struct {
	log            *logger.Logger
	models         *model_service.ModelService
	upload         *upload_service.UploadService
	maxUploadBytes int64
	maxImages      int
}

func NewModelsHandler(
	log *logger.Logger,
	models *model_service.ModelService,
	upload *upload_service.UploadService,
	maxUploadBytes int64,
	maxImages int,
) *ModelsHandler {
	return &ModelsHandler{
		log:            log,
		models:         models,
		upload:         upload,
		maxUploadBytes: maxUploadBytes,
		maxImages:      maxImages,
	}
}
