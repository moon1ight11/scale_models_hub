package admin_handlers

import (
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/delivery/httpx"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/services/catalog_service"

	"github.com/gin-gonic/gin"
)

// CreateCategory godoc
// @Summary      Создать категорию
// @Tags         admin
// @Security     CookieAuth
// @Security     CSRFHeader
// @Accept       json
// @Produce      json
// @Param        body  body      categoryRequest  true  "Категория"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse
// @Router       /admin/categories [post]
func (h *AdminHandler) CreateCategory(c *gin.Context) {
	var req categoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело", map[string]any{"body": "invalid"}))
		return
	}
	x, err := h.catalog.CreateCategory(c.Request.Context(),
		catalog_service.CategoryInput{Name: req.Name, Slug: req.Slug})
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.Created(c, httpx.CategoryJSON(x))
}

// UpdateCategory godoc
// @Summary      Обновить категорию
// @Tags         admin
// @Security     CookieAuth
// @Security     CSRFHeader
// @Accept       json
// @Produce      json
// @Param        id    path      int              true  "ID категории"
// @Param        body  body      categoryRequest  true  "Категория"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      404   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse
// @Router       /admin/categories/{id} [put]
func (h *AdminHandler) UpdateCategory(c *gin.Context) {
	id, ok := httpx.ParseID(c, h.log, "id")
	if !ok {
		return
	}
	var req categoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело", map[string]any{"body": "invalid"}))
		return
	}
	x, err := h.catalog.UpdateCategory(c.Request.Context(), id,
		catalog_service.CategoryInput{Name: req.Name, Slug: req.Slug})
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.OK(c, httpx.CategoryJSON(x))
}

// DeleteCategory godoc
// @Summary      Удалить категорию
// @Tags         admin
// @Security     CookieAuth
// @Security     CSRFHeader
// @Param        id   path  int  true  "ID категории"
// @Success      204
// @Failure      401  {object}  httpx.ErrorResponse
// @Failure      403  {object}  httpx.ErrorResponse
// @Failure      404  {object}  httpx.ErrorResponse
// @Failure      409  {object}  httpx.ErrorResponse
// @Router       /admin/categories/{id} [delete]
func (h *AdminHandler) DeleteCategory(c *gin.Context) {
	id, ok := httpx.ParseID(c, h.log, "id")
	if !ok {
		return
	}
	if err := h.catalog.DeleteCategory(c.Request.Context(), id); err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.NoContent(c)
}

// CreateSubcategory godoc
// @Summary      Создать подкатегорию
// @Tags         admin
// @Security     CookieAuth
// @Security     CSRFHeader
// @Accept       json
// @Produce      json
// @Param        body  body      subcategoryRequest  true  "Подкатегория"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse
// @Router       /admin/subcategories [post]
func (h *AdminHandler) CreateSubcategory(c *gin.Context) {
	var req subcategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело", map[string]any{"body": "invalid"}))
		return
	}
	x, err := h.catalog.CreateSubcategory(c.Request.Context(), catalog_service.SubcategoryInput{
		CategoryID: req.CategoryID, Name: req.Name, Slug: req.Slug,
	})
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.Created(c, httpx.SubcategoryJSON(x))
}

// UpdateSubcategory godoc
// @Summary      Обновить подкатегорию
// @Tags         admin
// @Security     CookieAuth
// @Security     CSRFHeader
// @Accept       json
// @Produce      json
// @Param        id    path      int                 true  "ID подкатегории"
// @Param        body  body      subcategoryRequest  true  "Подкатегория"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      404   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse
// @Router       /admin/subcategories/{id} [put]
func (h *AdminHandler) UpdateSubcategory(c *gin.Context) {
	id, ok := httpx.ParseID(c, h.log, "id")
	if !ok {
		return
	}
	var req subcategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело", map[string]any{"body": "invalid"}))
		return
	}
	x, err := h.catalog.UpdateSubcategory(c.Request.Context(), id, catalog_service.SubcategoryInput{
		CategoryID: req.CategoryID, Name: req.Name, Slug: req.Slug,
	})
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.OK(c, httpx.SubcategoryJSON(x))
}

// DeleteSubcategory godoc
// @Summary      Удалить подкатегорию
// @Tags         admin
// @Security     CookieAuth
// @Security     CSRFHeader
// @Param        id   path  int  true  "ID подкатегории"
// @Success      204
// @Failure      401  {object}  httpx.ErrorResponse
// @Failure      403  {object}  httpx.ErrorResponse
// @Failure      404  {object}  httpx.ErrorResponse
// @Failure      409  {object}  httpx.ErrorResponse
// @Router       /admin/subcategories/{id} [delete]
func (h *AdminHandler) DeleteSubcategory(c *gin.Context) {
	id, ok := httpx.ParseID(c, h.log, "id")
	if !ok {
		return
	}
	if err := h.catalog.DeleteSubcategory(c.Request.Context(), id); err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.NoContent(c)
}

// CreateParameter godoc
// @Summary      Создать параметр
// @Tags         admin
// @Security     CookieAuth
// @Security     CSRFHeader
// @Accept       json
// @Produce      json
// @Param        body  body      parameterRequest  true  "Параметр"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse
// @Router       /admin/parameters [post]
func (h *AdminHandler) CreateParameter(c *gin.Context) {
	var req parameterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело", map[string]any{"body": "invalid"}))
		return
	}
	x, err := h.catalog.CreateParameter(c.Request.Context(), catalog_service.ParameterInput{
		SubcategoryID: req.SubcategoryID,
		Name:          req.Name,
		Type:          models.ParamType(req.Type),
		Options:       req.Options,
		Unit:          req.Unit,
		IsFilterable:  req.IsFilterable,
		IsRequired:    req.IsRequired,
		SortOrder:     req.SortOrder,
	})
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.Created(c, httpx.ParameterJSON(x))
}

// UpdateParameter godoc
// @Summary      Обновить параметр
// @Tags         admin
// @Security     CookieAuth
// @Security     CSRFHeader
// @Accept       json
// @Produce      json
// @Param        id    path      int               true  "ID параметра"
// @Param        body  body      parameterRequest  true  "Параметр"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      404   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse
// @Router       /admin/parameters/{id} [put]
func (h *AdminHandler) UpdateParameter(c *gin.Context) {
	id, ok := httpx.ParseID(c, h.log, "id")
	if !ok {
		return
	}
	var req parameterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело", map[string]any{"body": "invalid"}))
		return
	}
	if req.Type != "" {
		if err := h.parameter.CheckTypeChangeAllowed(c.Request.Context(), id, models.ParamType(req.Type)); err != nil {
			httpx.RespondError(c, h.log, err)
			return
		}
	}
	x, err := h.catalog.UpdateParameter(c.Request.Context(), id, catalog_service.ParameterInput{
		SubcategoryID: req.SubcategoryID,
		Name:          req.Name,
		Type:          models.ParamType(req.Type),
		Options:       req.Options,
		Unit:          req.Unit,
		IsFilterable:  req.IsFilterable,
		IsRequired:    req.IsRequired,
		SortOrder:     req.SortOrder,
	})
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.OK(c, httpx.ParameterJSON(x))
}

// DeleteParameter godoc
// @Summary      Удалить параметр
// @Description  Удаляет parameter_def и чистит ключ из parameters всех моделей подкатегории
// @Tags         admin
// @Security     CookieAuth
// @Security     CSRFHeader
// @Param        id   path  int  true  "ID параметра"
// @Success      204
// @Failure      401  {object}  httpx.ErrorResponse
// @Failure      403  {object}  httpx.ErrorResponse
// @Failure      404  {object}  httpx.ErrorResponse
// @Router       /admin/parameters/{id} [delete]
func (h *AdminHandler) DeleteParameter(c *gin.Context) {
	id, ok := httpx.ParseID(c, h.log, "id")
	if !ok {
		return
	}
	if _, err := h.parameter.DeleteParameter(c.Request.Context(), id); err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.NoContent(c)
}

// CreateBrand godoc
// @Summary      Создать марку
// @Tags         admin
// @Security     CookieAuth
// @Security     CSRFHeader
// @Accept       json
// @Produce      json
// @Param        body  body      brandRequest  true  "Марка"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse
// @Router       /admin/brands [post]
func (h *AdminHandler) CreateBrand(c *gin.Context) {
	var req brandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело", map[string]any{"body": "invalid"}))
		return
	}
	x, err := h.catalog.CreateBrand(c.Request.Context(), catalog_service.BrandInput{
		CategoryID: req.CategoryID, Name: req.Name, Country: req.Country,
	})
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.Created(c, httpx.BrandJSON(x))
}

// UpdateBrand godoc
// @Summary      Обновить марку
// @Tags         admin
// @Security     CookieAuth
// @Security     CSRFHeader
// @Accept       json
// @Produce      json
// @Param        id    path      int           true  "ID марки"
// @Param        body  body      brandRequest  true  "Марка"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      404   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse
// @Router       /admin/brands/{id} [put]
func (h *AdminHandler) UpdateBrand(c *gin.Context) {
	id, ok := httpx.ParseID(c, h.log, "id")
	if !ok {
		return
	}
	var req brandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело", map[string]any{"body": "invalid"}))
		return
	}
	x, err := h.catalog.UpdateBrand(c.Request.Context(), id, catalog_service.BrandInput{
		CategoryID: req.CategoryID, Name: req.Name, Country: req.Country,
	})
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.OK(c, httpx.BrandJSON(x))
}

// DeleteBrand godoc
// @Summary      Удалить марку
// @Tags         admin
// @Security     CookieAuth
// @Security     CSRFHeader
// @Param        id   path  int  true  "ID марки"
// @Success      204
// @Failure      401  {object}  httpx.ErrorResponse
// @Failure      403  {object}  httpx.ErrorResponse
// @Failure      404  {object}  httpx.ErrorResponse
// @Failure      409  {object}  httpx.ErrorResponse
// @Router       /admin/brands/{id} [delete]
func (h *AdminHandler) DeleteBrand(c *gin.Context) {
	id, ok := httpx.ParseID(c, h.log, "id")
	if !ok {
		return
	}
	if err := h.catalog.DeleteBrand(c.Request.Context(), id); err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.NoContent(c)
}

// CreateScale godoc
// @Summary      Создать масштаб
// @Tags         admin
// @Security     CookieAuth
// @Security     CSRFHeader
// @Accept       json
// @Produce      json
// @Param        body  body      scaleRequest  true  "Масштаб"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse
// @Router       /admin/scales [post]
func (h *AdminHandler) CreateScale(c *gin.Context) {
	var req scaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело", map[string]any{"body": "invalid"}))
		return
	}
	x, err := h.catalog.CreateScale(c.Request.Context(), catalog_service.ScaleInput{Value: req.Value})
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.Created(c, httpx.ScaleJSON(x))
}

// UpdateScale godoc
// @Summary      Обновить масштаб
// @Tags         admin
// @Security     CookieAuth
// @Security     CSRFHeader
// @Accept       json
// @Produce      json
// @Param        id    path      int           true  "ID масштаба"
// @Param        body  body      scaleRequest  true  "Масштаб"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      404   {object}  httpx.ErrorResponse
// @Failure      409   {object}  httpx.ErrorResponse
// @Router       /admin/scales/{id} [put]
func (h *AdminHandler) UpdateScale(c *gin.Context) {
	id, ok := httpx.ParseID(c, h.log, "id")
	if !ok {
		return
	}
	var req scaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело", map[string]any{"body": "invalid"}))
		return
	}
	x, err := h.catalog.UpdateScale(c.Request.Context(), id, catalog_service.ScaleInput{Value: req.Value})
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.OK(c, httpx.ScaleJSON(x))
}

// DeleteScale godoc
// @Summary      Удалить масштаб
// @Tags         admin
// @Security     CookieAuth
// @Security     CSRFHeader
// @Param        id   path  int  true  "ID масштаба"
// @Success      204
// @Failure      401  {object}  httpx.ErrorResponse
// @Failure      403  {object}  httpx.ErrorResponse
// @Failure      404  {object}  httpx.ErrorResponse
// @Failure      409  {object}  httpx.ErrorResponse
// @Router       /admin/scales/{id} [delete]
func (h *AdminHandler) DeleteScale(c *gin.Context) {
	id, ok := httpx.ParseID(c, h.log, "id")
	if !ok {
		return
	}
	if err := h.catalog.DeleteScale(c.Request.Context(), id); err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.NoContent(c)
}
