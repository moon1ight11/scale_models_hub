package catalog_handlers

import (
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/delivery/httpx"

	"github.com/gin-gonic/gin"
)

// ListCategories godoc
// @Summary      Список категорий
// @Tags         catalog
// @Security     CookieAuth
// @Produce      json
// @Success      200   {object}  map[string]any
// @Failure      401   {object}  httpx.ErrorResponse
// @Router       /categories [get]
func (h *CatalogHandler) ListCategories(c *gin.Context) {
	items, err := h.catalog.ListCategories(c.Request.Context())
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, x := range items {
		out = append(out, httpx.CategoryJSON(x))
	}
	httpx.OK(c, gin.H{"items": out})
}

// ListSubcategories godoc
// @Summary      Подкатегории категории
// @Tags         catalog
// @Security     CookieAuth
// @Produce      json
// @Param        id   path      string  true  "ID категории (uuid)"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  httpx.ErrorResponse
// @Failure      401  {object}  httpx.ErrorResponse
// @Router       /categories/{id}/subcategories [get]
func (h *CatalogHandler) ListSubcategories(c *gin.Context) {
	catID, ok := httpx.ParseUUID(c, h.log, "id")
	if !ok {
		return
	}
	items, err := h.catalog.ListSubcategories(c.Request.Context(), catID)
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, x := range items {
		out = append(out, httpx.SubcategoryJSON(x))
	}
	httpx.OK(c, gin.H{"items": out})
}

// ListParameters godoc
// @Summary      Параметры подкатегории
// @Tags         catalog
// @Security     CookieAuth
// @Produce      json
// @Param        id   path      string  true  "ID подкатегории (uuid)"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  httpx.ErrorResponse
// @Failure      401  {object}  httpx.ErrorResponse
// @Router       /subcategories/{id}/parameters [get]
func (h *CatalogHandler) ListParameters(c *gin.Context) {
	subID, ok := httpx.ParseUUID(c, h.log, "id")
	if !ok {
		return
	}
	items, err := h.catalog.ListParameters(c.Request.Context(), subID)
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, x := range items {
		out = append(out, httpx.ParameterJSON(x))
	}
	httpx.OK(c, gin.H{"items": out})
}

// ListManufacturers godoc
// @Summary      Производители категории
// @Tags         catalog
// @Security     CookieAuth
// @Produce      json
// @Param        category_id  query     string  true  "ID категории (uuid)"
// @Success      200          {object}  map[string]any
// @Failure      400          {object}  httpx.ErrorResponse
// @Failure      401          {object}  httpx.ErrorResponse
// @Router       /manufacturers [get]
func (h *CatalogHandler) ListManufacturers(c *gin.Context) {
	catID, ok := httpx.ParseQueryUUID(c, h.log, "category_id")
	if !ok {
		return
	}
	if catID == nil {
		httpx.RespondError(c, h.log, apperr.Validation("category_id обязателен",
			map[string]any{"category_id": "required"}))
		return
	}
	items, err := h.catalog.ListManufacturers(c.Request.Context(), *catID)
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, x := range items {
		out = append(out, httpx.ManufacturerJSON(x))
	}
	httpx.OK(c, gin.H{"items": out})
}

// ListMarques godoc
// @Summary      Марки категории
// @Tags         catalog
// @Security     CookieAuth
// @Produce      json
// @Param        category_id  query     string  true  "ID категории (uuid)"
// @Success      200          {object}  map[string]any
// @Failure      400          {object}  httpx.ErrorResponse
// @Failure      401          {object}  httpx.ErrorResponse
// @Router       /marques [get]
func (h *CatalogHandler) ListMarques(c *gin.Context) {
	catID, ok := httpx.ParseQueryUUID(c, h.log, "category_id")
	if !ok {
		return
	}
	if catID == nil {
		httpx.RespondError(c, h.log, apperr.Validation("category_id обязателен",
			map[string]any{"category_id": "required"}))
		return
	}
	items, err := h.catalog.ListMarques(c.Request.Context(), *catID)
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, x := range items {
		out = append(out, httpx.MarqueJSON(x))
	}
	httpx.OK(c, gin.H{"items": out})
}

// ListScales godoc
// @Summary      Список масштабов
// @Tags         catalog
// @Security     CookieAuth
// @Produce      json
// @Success      200  {object}  map[string]any
// @Failure      401  {object}  httpx.ErrorResponse
// @Router       /scales [get]
func (h *CatalogHandler) ListScales(c *gin.Context) {
	items, err := h.catalog.ListScales(c.Request.Context())
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, x := range items {
		out = append(out, httpx.ScaleJSON(x))
	}
	httpx.OK(c, gin.H{"items": out})
}
