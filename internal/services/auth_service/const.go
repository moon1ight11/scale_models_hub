package auth_service

import "time"

const (
	bcryptCost = 12
	jwtTTL     = 24 * time.Hour
)
