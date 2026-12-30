package catalog_handlers

import (
	"scale_models_hub/internal/services/catalog_service"
	"scale_models_hub/pkg/logger"
)

type CatalogHandler struct {
	log     *logger.Logger
	catalog *catalog_service.CatalogService
}

func NewCatalogHandler(
	log *logger.Logger,
	catalog *catalog_service.CatalogService,
) *CatalogHandler {
	return &CatalogHandler{
		log:     log,
		catalog: catalog,
	}
}
