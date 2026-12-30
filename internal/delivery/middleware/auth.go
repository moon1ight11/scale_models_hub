package middleware

import (
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/delivery/httpx"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/services/auth_service"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	CtxKeyUserID = "user_id"
	CtxKeyRole   = "user_role"
)

const accessTokenCookie = "access_token"

func Auth(auth *auth_service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie(accessTokenCookie)
		if err != nil || strings.TrimSpace(cookie) == "" {
			c.Next()
			return
		}
		uid, role, err := auth.ParseToken(cookie)
		if err != nil {
			c.Next()
			return
		}
		c.Set(CtxKeyUserID, uid)
		c.Set(CtxKeyRole, role)
		c.Next()
	}
}

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := c.Get(CtxKeyUserID); !ok {
			httpx.RespondError(c, nil, apperr.Unauthorized("требуется авторизация"))
			c.Abort()
			return
		}
		c.Next()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		v, ok := c.Get(CtxKeyRole)
		if !ok {
			httpx.RespondError(c, nil, apperr.Unauthorized("требуется авторизация"))
			c.Abort()
			return
		}
		role, _ := v.(models.Role)
		if role != models.RoleAdmin {
			httpx.RespondError(c, nil, apperr.Forbidden("нет прав"))
			c.Abort()
			return
		}
		c.Next()
	}
}

func UserIDFrom(c *gin.Context) (uuid.UUID, bool) {
	v, ok := c.Get(CtxKeyUserID)
	if !ok {
		return uuid.Nil, false
	}
	id, ok := v.(uuid.UUID)
	return id, ok
}

func IsAdminFrom(c *gin.Context) bool {
	v, ok := c.Get(CtxKeyRole)
	if !ok {
		return false
	}
	r, _ := v.(models.Role)
	return r == models.RoleAdmin
}
