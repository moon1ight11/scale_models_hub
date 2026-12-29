package upload_service

import (
	"io"
	"scale_models_hub/internal/models"
)

type UploadResult struct {
	Images []models.ModelImage
}

type UploadFile struct {
	Reader io.Reader
	Size   int64
	Name   string
}
