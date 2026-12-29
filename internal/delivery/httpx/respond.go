package httpx

import (
	"errors"
	"net/http"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/pkg/logger"

	"github.com/gin-gonic/gin"
)

const requestIDKey = "request_id"

func requestIDFrom(c *gin.Context) string {
	if v, ok := c.Get(requestIDKey); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func RespondError(c *gin.Context, log *logger.Logger, err error) {
	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		if appErr.HTTPStatus >= 500 && log != nil {
			log.Error("handler error",
				"component", "http",
				"request_id", requestIDFrom(c),
				"code", appErr.Code,
				"err", appErr.Err,
			)
		}
		body := gin.H{
			"code":    appErr.Code,
			"message": appErr.Message,
		}
		if len(appErr.Details) > 0 {
			body["details"] = appErr.Details
		}
		c.AbortWithStatusJSON(appErr.HTTPStatus, gin.H{"error": body})
		return
	}

	if log != nil {
		log.Error("unhandled error",
			"component", "http",
			"request_id", requestIDFrom(c),
			"err", err,
		)
	}
	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
		"error": gin.H{
			"code":    apperr.CodeInternal,
			"message": "внутренняя ошибка сервера",
		},
	})
}

func OK(c *gin.Context, body any)      { c.JSON(http.StatusOK, body) }
func Created(c *gin.Context, body any) { c.JSON(http.StatusCreated, body) }
func NoContent(c *gin.Context)         { c.Status(http.StatusNoContent) }
