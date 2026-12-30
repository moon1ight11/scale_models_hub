package users_handlers

import (
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/delivery/handlers/models_handlers"
	"scale_models_hub/internal/delivery/httpx"
	"scale_models_hub/internal/delivery/middleware"
	"scale_models_hub/internal/services/user_service"

	"github.com/gin-gonic/gin"
)

// Me godoc
// @Summary      Мой профиль
// @Tags         users
// @Security     CookieAuth
// @Produce      json
// @Success      200  {object}  map[string]any
// @Failure      401  {object}  httpx.ErrorResponse
// @Router       /users/me [get]
func (h *UserHandler) Me(c *gin.Context) {
	uid, ok := middleware.UserIDFrom(c)
	if !ok {
		httpx.RespondError(c, h.log, apperr.Unauthorized("требуется авторизация"))
		return
	}
	u, err := h.users.Me(c.Request.Context(), uid)
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.OK(c, gin.H{"user": httpx.UserJSON(u)})
}

// UpdateMe godoc
// @Summary      Обновить профиль
// @Tags         users
// @Security     CookieAuth
// @Security     CSRFHeader
// @Accept       json
// @Produce      json
// @Param        body  body      updateRequest  true  "Данные профиля"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse
// @Router       /users/me [put]
func (h *UserHandler) UpdateMe(c *gin.Context) {
	uid, ok := middleware.UserIDFrom(c)
	if !ok {
		httpx.RespondError(c, h.log, apperr.Unauthorized("требуется авторизация"))
		return
	}
	var req updateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело", map[string]any{"body": "invalid"}))
		return
	}
	u, err := h.users.UpdateMe(c.Request.Context(), uid, user_service.UpdateInput{
		Username: req.Username,
		Phone:    req.Phone,
		City:     req.City,
	})
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.OK(c, gin.H{"user": httpx.UserJSON(u)})
}

// Stats godoc
// @Summary      Статистика пользователя
// @Tags         users
// @Security     CookieAuth
// @Produce      json
// @Success      200  {object}  map[string]any
// @Failure      401  {object}  httpx.ErrorResponse
// @Router       /users/me/stats [get]
func (h *UserHandler) Stats(c *gin.Context) {
	uid, ok := middleware.UserIDFrom(c)
	if !ok {
		httpx.RespondError(c, h.log, apperr.Unauthorized("требуется авторизация"))
		return
	}
	st, err := h.users.Stats(c.Request.Context(), uid)
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}

	httpx.OK(c, httpx.UserStatsJSON(st))
}

// ChangePassword godoc
// @Summary      Сменить пароль
// @Tags         users
// @Security     CookieAuth
// @Security     CSRFHeader
// @Accept       json
// @Produce      json
// @Param        body  body      changePasswordRequest  true  "Текущий и новый пароль"
// @Success      204
// @Failure      400  {object}  httpx.ErrorResponse
// @Failure      401  {object}  httpx.ErrorResponse
// @Router       /users/me/password [put]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	uid, ok := middleware.UserIDFrom(c)
	if !ok {
		httpx.RespondError(c, h.log, apperr.Unauthorized("требуется авторизация"))
		return
	}
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело",
			map[string]any{"body": "invalid"}))
		return
	}
	if err := h.users.ChangePassword(c.Request.Context(), uid, user_service.ChangePasswordInput{
		CurrentPassword: req.CurrentPassword,
		NewPassword:     req.NewPassword,
		ConfirmPassword: req.ConfirmPassword,
	}); err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.NoContent(c)
}

// MyModels godoc
// @Summary      Мой гараж
// @Description  Только модели текущего пользователя, те же фильтры что у /models
// @Tags         users
// @Security     CookieAuth
// @Produce      json
// @Param        page            query     int     false  "Страница"
// @Param        limit           query     int     false  "Лимит"
// @Param        sort            query     string  false  "Сортировка"
// @Param        category_id     query     int     false  "ID категории"
// @Param        subcategory_id  query     int     false  "ID подкатегории"
// @Param        brand_id        query     int     false  "ID марки"
// @Param        scale_id        query     int     false  "ID масштаба"
// @Param        search          query     string  false  "Поиск"
// @Success      200             {object}  map[string]any
// @Failure      400             {object}  httpx.ErrorResponse
// @Failure      401             {object}  httpx.ErrorResponse
// @Router       /users/me/models [get]
func (h *UserHandler) MyModels(c *gin.Context) {
	uid, ok := middleware.UserIDFrom(c)
	if !ok {
		httpx.RespondError(c, h.log, apperr.Unauthorized("требуется авторизация"))
		return
	}
	f, ok := models_handlers.ParseListFilter(c, h.log, &uid)
	if !ok {
		return
	}
	items, total, err := h.models.List(c.Request.Context(), f)
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, x := range items {
		out = append(out, httpx.ModelWithRefsJSON(x))
	}
	httpx.OK(c, gin.H{
		"items": out,
		"total": total,
		"page":  f.Page,
		"limit": f.Limit,
	})
}
