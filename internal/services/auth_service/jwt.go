package auth_service

import (
	"fmt"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func (s *AuthService) IssueToken(user models.User) (string, error) {
	now := time.Now()
	claims := Claims{
		Role: string(user.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", user.ID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(jwtTTL)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString(s.jwtSecret)
}

func (s *AuthService) ParseToken(tokenStr string) (int64, models.Role, error) {
	var claims Claims
	tok, err := jwt.ParseWithClaims(tokenStr, &claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.jwtSecret, nil
	})
	if err != nil || !tok.Valid {
		return 0, "", apperr.Unauthorized("недействительный токен")
	}

	var uid int64
	if _, err := fmt.Sscanf(claims.Subject, "%d", &uid); err != nil || uid <= 0 {
		return 0, "", apperr.Unauthorized("недействительный токен")
	}
	return uid, models.Role(claims.Role), nil
}
