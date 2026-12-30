package auth_handlers

import (
	"github.com/gin-gonic/gin"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/delivery/httpx"
	"scale_models_hub/internal/delivery/middleware"
	"scale_models_hub/internal/services/auth_service"
)

// Register godoc
// @Summary      Регистрация
// @Description  Создаёт пользователя, ставит cookie access_token и csrf_token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      registerRequest  true  "Данные регистрации"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело запроса",
			map[string]any{"body": "invalid_json"}))
		return
	}

	user, token, err := h.auth.Register(c.Request.Context(), auth_service.RegisterInput{
		Username:        req.Username,
		Phone:           req.Phone,
		City:            req.City,
		Password:        req.Password,
		ConfirmPassword: req.ConfirmPassword,
	})
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}

	csrf, err := middleware.GenerateCSRFToken()
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	h.setAuthCookies(c, token, csrf)
	httpx.Created(c, gin.H{"user": httpx.UserJSON(user)})
}

// Login godoc
// @Summary      Вход
// @Description  Аутентификация по username + password, ставит cookie
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      loginRequest  true  "Данные входа"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      429   {object}  httpx.ErrorResponse
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело запроса",
			map[string]any{"body": "invalid_json"}))
		return
	}

	user, token, err := h.auth.Login(c.Request.Context(), auth_service.LoginInput{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}

	csrf, err := middleware.GenerateCSRFToken()
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	h.setAuthCookies(c, token, csrf)
	httpx.OK(c, gin.H{"user": httpx.UserJSON(user)})
}

// Logout godoc
// @Summary      Выход
// @Description  Очищает cookie access_token и csrf_token
// @Tags         auth
// @Security     CookieAuth
// @Security     CSRFHeader
// @Success      204
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	h.clearAuthCookies(c)
	httpx.NoContent(c)
}

// Me godoc
// @Summary      Текущий пользователь
// @Tags         auth
// @Security     CookieAuth
// @Produce      json
// @Success      200   {object}  map[string]any
// @Failure      401   {object}  httpx.ErrorResponse
// @Router       /auth/me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	uid, ok := middleware.UserIDFrom(c)
	if !ok {
		httpx.RespondError(c, h.log, apperr.Unauthorized("требуется авторизация"))
		return
	}
	user, err := h.user.Me(c.Request.Context(), uid)
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.OK(c, gin.H{"user": httpx.UserJSON(user)})
}
