package auth_handlers

import (
	"scale_models_hub/internal/services/auth_service"
	"scale_models_hub/internal/services/user_service"
	"scale_models_hub/pkg/logger"
)

type AuthHandler struct {
	log    *logger.Logger
	auth   *auth_service.AuthService
	user   *user_service.UserService
	secure bool
}

func NewAuthHandler(
	log *logger.Logger,
	auth *auth_service.AuthService,
	user *user_service.UserService,
	secure bool,
) *AuthHandler {
	return &AuthHandler{
		log:    log,
		auth:   auth,
		user:   user,
		secure: secure,
	}
}
