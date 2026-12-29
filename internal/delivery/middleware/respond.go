package middleware

import (
	"errors"
	"net/http"
	"scale_models_hub/internal/apperr"

	"github.com/gin-gonic/gin"
)

func respondError(c *gin.Context, err error) {
	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		c.AbortWithStatusJSON(appErr.HTTPStatus, gin.H{
			"error": gin.H{
				"code":    appErr.Code,
				"message": appErr.Message,
				"details": appErr.Details,
			},
		})
		return
	}
	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
		"error": gin.H{
			"code":    apperr.CodeInternal,
			"message": "внутренняя ошибка сервера",
		},
	})
}
