package httpx

import (
	"scale_models_hub/internal/apperr"
	"scale_models_hub/pkg/logger"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func ParseUUID(c *gin.Context, log *logger.Logger, name string) (uuid.UUID, bool) {
	raw := c.Param(name)
	id, err := uuid.Parse(raw)
	if err != nil {
		RespondError(c, log, apperr.Validation("некорректный id",
			map[string]any{name: "invalid"}))
		return uuid.Nil, false
	}
	return id, true
}

func ParseQueryUUID(c *gin.Context, log *logger.Logger, name string) (*uuid.UUID, bool) {
	raw := c.Query(name)
	if raw == "" {
		return nil, true
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		RespondError(c, log, apperr.Validation("некорректный параметр "+name,
			map[string]any{name: "invalid"}))
		return nil, false
	}
	return &id, true
}

func ParsePagination(c *gin.Context, log *logger.Logger) (page, limit int, ok bool) {
	page = 1
	limit = 10

	if raw := c.Query("page"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			RespondError(c, log, apperr.Validation("page: целое ≥ 1",
				map[string]any{"page": "invalid"}))
			return 0, 0, false
		}
		page = v
	}
	if raw := c.Query("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 || v > 100 {
			RespondError(c, log, apperr.Validation("limit: целое 1–100",
				map[string]any{"limit": "invalid"}))
			return 0, 0, false
		}
		limit = v
	}
	return page, limit, true
}
