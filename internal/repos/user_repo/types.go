package user_repo

import (
	"time"

	"github.com/google/uuid"
)

type row struct {
	ID           uuid.UUID
	Username     string
	Phone        *string
	City         *string
	PasswordHash string
	Role         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type CategoryCount struct {
	CategoryID   uuid.UUID
	CategoryName string
	Count        int64
}

type SubcategoryCount struct {
	SubcategoryID   uuid.UUID
	SubcategoryName string
	CategoryName    string
	Count           int64
}

type ScaleCount struct {
	ScaleID    uuid.UUID
	ScaleValue string
	Count      int64
}

type YearCount struct {
	Year  int
	Count int64
}
