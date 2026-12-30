package admin_handlers

import (
	"scale_models_hub/internal/services/catalog_service"
	"scale_models_hub/internal/services/parameter_service"
	"scale_models_hub/internal/services/user_service"
	"scale_models_hub/pkg/logger"
)

type AdminHandler struct {
	log       *logger.Logger
	catalog   *catalog_service.CatalogService
	parameter *parameter_service.ParameterService
	users     *user_service.UserService
}

func NewAdminHandler(
	log *logger.Logger,
	catalog *catalog_service.CatalogService,
	parameter *parameter_service.ParameterService,
	users *user_service.UserService,
) *AdminHandler {
	return &AdminHandler{
		log:       log,
		catalog:   catalog,
		parameter: parameter,
		users:     users,
	}
}
