package middleware

import (
	"runtime/debug"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/delivery/httpx"
	"scale_models_hub/pkg/logger"

	"github.com/gin-gonic/gin"
)

func Recoverer(log *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				log.Error("panic recovered",
					"component", "http",
					"request_id", RequestIDFrom(c),
					"panic", r,
					"stack", string(debug.Stack()),
				)
				httpx.RespondError(c, log, apperr.Internal(nil))
				c.Abort()
			}
		}()
		c.Next()
	}
}
