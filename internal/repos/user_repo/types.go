package user_repo

import "time"

type row struct {
	ID           int64
	Username     string
	Phone        *string
	City         *string
	PasswordHash string
	Role         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type CategoryCount struct {
	CategoryID   int64
	CategoryName string
	Count        int64
}

type SubcategoryCount struct {
	SubcategoryID   int64
	SubcategoryName string
	CategoryName    string
	Count           int64
}

type ScaleCount struct {
	ScaleID    int64
	ScaleValue string
	Count      int64
}

type YearCount struct {
	Year  int
	Count int64
}
