package models_handlers

import (
	"errors"
	"fmt"
	"net/http"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/delivery/httpx"
	"scale_models_hub/internal/delivery/middleware"
	"scale_models_hub/internal/services/model_service"
	"scale_models_hub/internal/services/upload_service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// List godoc
// @Summary      Лента моделей
// @Description  Все модели всех пользователей с фильтрами, сортировкой, пагинацией
// @Tags         models
// @Security     CookieAuth
// @Produce      json
// @Param        page             query     int     false  "Страница" default(1)
// @Param        limit            query     int     false  "Лимит" default(10)
// @Param        sort             query     string  false  "Сортировка" Enums(created_at_desc,created_at_asc,name_asc,name_desc)
// @Param        category_id      query     string  false  "ID категории (uuid)"
// @Param        subcategory_id   query     string  false  "ID подкатегории (uuid)"
// @Param        manufacturer_id  query     string  false  "ID производителя (uuid)"
// @Param        marque_id        query     string  false  "ID марки (uuid)"
// @Param        scale_id         query     string  false  "ID масштаба (uuid)"
// @Param        search           query     string  false  "Поиск по названию"
// @Success      200              {object}  map[string]any
// @Failure      400              {object}  httpx.ErrorResponse
// @Failure      401              {object}  httpx.ErrorResponse
// @Router       /models [get]
func (h *ModelsHandler) List(c *gin.Context) {
	f, ok := ParseListFilter(c, h.log, nil)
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

// GetByID godoc
// @Summary      Модель по ID
// @Tags         models
// @Security     CookieAuth
// @Produce      json
// @Param        id   path      string  true  "ID модели (uuid)"
// @Success      200  {object}  map[string]any
// @Failure      400  {object}  httpx.ErrorResponse
// @Failure      401  {object}  httpx.ErrorResponse
// @Failure      404  {object}  httpx.ErrorResponse
// @Router       /models/{id} [get]
func (h *ModelsHandler) GetByID(c *gin.Context) {
	id, ok := httpx.ParseUUID(c, h.log, "id")
	if !ok {
		return
	}
	m, err := h.models.GetByID(c.Request.Context(), id)
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.OK(c, httpx.ModelWithRefsJSON(m))
}

// Create godoc
// @Summary      Создать модель
// @Tags         models
// @Security     CookieAuth
// @Security     CSRFHeader
// @Accept       json
// @Produce      json
// @Param        body  body      modelRequest  true  "Модель"
// @Success      201   {object}  map[string]any
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      429   {object}  httpx.ErrorResponse
// @Router       /models [post]
func (h *ModelsHandler) Create(c *gin.Context) {
	uid, ok := middleware.UserIDFrom(c)
	if !ok {
		httpx.RespondError(c, h.log, apperr.Unauthorized("требуется авторизация"))
		return
	}
	var req modelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело", map[string]any{"body": "invalid"}))
		return
	}
	m, err := h.models.Create(c.Request.Context(), model_service.CreateInput{
		UserID:         uid,
		CategoryID:     req.CategoryID,
		SubcategoryID:  req.SubcategoryID,
		ManufacturerID: req.ManufacturerID,
		MarqueID:       req.MarqueID,
		ScaleID:        req.ScaleID,
		Name:           req.Name,
		Description:    req.Description,
		Parameters:     req.Parameters,
	})
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.Created(c, gin.H{"id": m.ID})
}

// Update godoc
// @Summary      Обновить модель
// @Tags         models
// @Security     CookieAuth
// @Security     CSRFHeader
// @Accept       json
// @Produce      json
// @Param        id    path      string        true  "ID модели (uuid)"
// @Param        body  body      modelRequest  true  "Модель"
// @Success      200   {object}  map[string]any
// @Failure      400   {object}  httpx.ErrorResponse
// @Failure      401   {object}  httpx.ErrorResponse
// @Failure      403   {object}  httpx.ErrorResponse
// @Failure      404   {object}  httpx.ErrorResponse
// @Router       /models/{id} [put]
func (h *ModelsHandler) Update(c *gin.Context) {
	id, ok := httpx.ParseUUID(c, h.log, "id")
	if !ok {
		return
	}
	uid, ok := middleware.UserIDFrom(c)
	if !ok {
		httpx.RespondError(c, h.log, apperr.Unauthorized("требуется авторизация"))
		return
	}
	isAdmin := middleware.IsAdminFrom(c)

	var req modelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректное тело", map[string]any{"body": "invalid"}))
		return
	}

	in := model_service.UpdateInput{}
	if req.CategoryID != uuid.Nil {
		v := req.CategoryID
		in.CategoryID = &v
	}
	if req.SubcategoryID != uuid.Nil {
		v := req.SubcategoryID
		in.SubcategoryID = &v
	}
	if req.ManufacturerID != uuid.Nil {
		v := req.ManufacturerID
		in.ManufacturerID = &v
	}
	if req.ScaleID != uuid.Nil {
		v := req.ScaleID
		in.ScaleID = &v
	}
	if req.Name != "" {
		v := req.Name
		in.Name = &v
	}
	in.MarqueID = req.MarqueID
	in.MarqueSet = true
	in.Description = req.Description
	in.Parameters = req.Parameters

	m, err := h.models.Update(c.Request.Context(), id, uid, isAdmin, in)
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.OK(c, gin.H{"id": m.ID})
}

// Delete godoc
// @Summary      Удалить модель
// @Description  Удаляет модель, её изображения и файлы с диска
// @Tags         models
// @Security     CookieAuth
// @Security     CSRFHeader
// @Param        id   path  string  true  "ID модели (uuid)"
// @Success      204
// @Failure      401  {object}  httpx.ErrorResponse
// @Failure      403  {object}  httpx.ErrorResponse
// @Failure      404  {object}  httpx.ErrorResponse
// @Router       /models/{id} [delete]
func (h *ModelsHandler) Delete(c *gin.Context) {
	id, ok := httpx.ParseUUID(c, h.log, "id")
	if !ok {
		return
	}
	uid, ok := middleware.UserIDFrom(c)
	if !ok {
		httpx.RespondError(c, h.log, apperr.Unauthorized("требуется авторизация"))
		return
	}
	isAdmin := middleware.IsAdminFrom(c)

	paths, err := h.models.Delete(c.Request.Context(), id, uid, isAdmin)
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	h.upload.RemoveFiles(paths)
	httpx.NoContent(c)
}

// UploadImages godoc
// @Summary      Загрузить фото
// @Description  multipart/form-data, поле files[] (до 5 файлов, JPEG/PNG/WebP, до 5 МБ)
// @Tags         models
// @Security     CookieAuth
// @Security     CSRFHeader
// @Accept       multipart/form-data
// @Produce      json
// @Param        id     path      string  true  "ID модели (uuid)"
// @Param        files  formData  file    true  "Файлы"
// @Success      200    {object}  map[string]any
// @Failure      400    {object}  httpx.ErrorResponse
// @Failure      401    {object}  httpx.ErrorResponse
// @Failure      403    {object}  httpx.ErrorResponse
// @Failure      409    {object}  httpx.ErrorResponse
// @Failure      413    {object}  httpx.ErrorResponse
// @Failure      429    {object}  httpx.ErrorResponse
// @Router       /models/{id}/images [post]
func (h *ModelsHandler) UploadImages(c *gin.Context) {
	id, ok := httpx.ParseUUID(c, h.log, "id")
	if !ok {
		return
	}
	uid, ok := middleware.UserIDFrom(c)
	if !ok {
		httpx.RespondError(c, h.log, apperr.Unauthorized("требуется авторизация"))
		return
	}
	isAdmin := middleware.IsAdminFrom(c)

	const overhead = 1 << 20
	maxTotal := h.maxUploadBytes*int64(h.maxImages) + overhead
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxTotal)

	form, err := c.MultipartForm()
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			httpx.RespondError(c, h.log, apperr.PayloadTooLarge(
				fmt.Sprintf("суммарный размер файлов превышает лимит")))
			return
		}
		httpx.RespondError(c, h.log, apperr.Validation("некорректный multipart",
			map[string]any{"form": "invalid"}))
		return
	}
	fhs := form.File["files"]
	if len(fhs) == 0 {
		httpx.RespondError(c, h.log, apperr.Validation("файлы не переданы",
			map[string]any{"files": "required"}))
		return
	}

	files := make([]upload_service.UploadFile, 0, len(fhs))
	closers := make([]interface{ Close() error }, 0, len(fhs))
	defer func() {
		for _, cl := range closers {
			_ = cl.Close()
		}
	}()

	for _, fh := range fhs {
		f, err := fh.Open()
		if err != nil {
			httpx.RespondError(c, h.log, apperr.Validation("не удалось открыть файл",
				map[string]any{"file": fh.Filename}))
			return
		}
		closers = append(closers, f)
		files = append(files, upload_service.UploadFile{
			Reader: f,
			Size:   fh.Size,
			Name:   fh.Filename,
		})
	}

	imgs, err := h.upload.Upload(c.Request.Context(), id, uid, isAdmin, files)
	if err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}

	out := make([]map[string]any, 0, len(imgs))
	for _, im := range imgs {
		out = append(out, httpx.ImageJSON(im))
	}
	httpx.OK(c, gin.H{"items": out})
}

// DeleteImage godoc
// @Summary      Удалить фото
// @Tags         models
// @Security     CookieAuth
// @Security     CSRFHeader
// @Param        id        path  string  true  "ID модели (uuid)"
// @Param        image_id  path  string  true  "ID фото (uuid)"
// @Success      204
// @Failure      401  {object}  httpx.ErrorResponse
// @Failure      403  {object}  httpx.ErrorResponse
// @Failure      404  {object}  httpx.ErrorResponse
// @Router       /models/{id}/images/{image_id} [delete]
func (h *ModelsHandler) DeleteImage(c *gin.Context) {
	modelID, ok := httpx.ParseUUID(c, h.log, "id")
	if !ok {
		return
	}
	imageID, err := uuid.Parse(c.Param("image_id"))
	if err != nil {
		httpx.RespondError(c, h.log, apperr.Validation("некорректный image_id",
			map[string]any{"image_id": "invalid"}))
		return
	}
	uid, ok := middleware.UserIDFrom(c)
	if !ok {
		httpx.RespondError(c, h.log, apperr.Unauthorized("требуется авторизация"))
		return
	}
	isAdmin := middleware.IsAdminFrom(c)

	if err := h.upload.DeleteImage(c.Request.Context(), modelID, imageID, uid, isAdmin); err != nil {
		httpx.RespondError(c, h.log, err)
		return
	}
	httpx.NoContent(c)
}
