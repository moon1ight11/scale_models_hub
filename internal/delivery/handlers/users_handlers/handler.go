package users_handlers

import (
	"scale_models_hub/internal/services/model_service"
	"scale_models_hub/internal/services/user_service"
	"scale_models_hub/pkg/logger"
)

type UserHandler struct {
	log    *logger.Logger
	users  *user_service.UserService
	models *model_service.ModelService
}

func NewUserHandler(
	log *logger.Logger,
	users *user_service.UserService,
	models *model_service.ModelService,
) *UserHandler {
	return &UserHandler{
		log:    log,
		users:  users,
		models: models,
	}
}
