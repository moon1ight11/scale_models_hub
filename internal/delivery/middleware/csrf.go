package middleware

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/delivery/httpx"

	"github.com/gin-gonic/gin"
)

const (
	CSRFCookieName = "csrf_token"
	CSRFHeaderName = "X-CSRF-Token"
)

func GenerateCSRFToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func CSRF() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}

		cookie, err := c.Cookie(CSRFCookieName)
		if err != nil || cookie == "" {
			httpx.RespondError(c, nil, apperr.Forbidden("отсутствует CSRF-токен"))
			c.Abort()
			return
		}
		header := c.GetHeader(CSRFHeaderName)
		if header == "" {
			httpx.RespondError(c, nil, apperr.Forbidden("отсутствует CSRF-заголовок"))
			c.Abort()
			return
		}
		if subtle.ConstantTimeCompare([]byte(cookie), []byte(header)) != 1 {
			httpx.RespondError(c, nil, apperr.Forbidden("неверный CSRF-токен"))
			c.Abort()
			return
		}
		c.Next()
	}
}
