package models

import "time"

type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

type User struct {
	ID           int64
	Username     string
	Phone        *string
	City         *string
	PasswordHash string
	Role         Role
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Category struct {
	ID        int64
	Name      string
	Slug      string
	CreatedAt time.Time
}

type Subcategory struct {
	ID         int64
	CategoryID int64
	Name       string
	Slug       string
	CreatedAt  time.Time
}

type ParamType string

const (
	ParamString ParamType = "string"
	ParamNumber ParamType = "number"
	ParamEnum   ParamType = "enum"
	ParamBool   ParamType = "bool"
)

type ParameterDef struct {
	ID            int64
	SubcategoryID int64
	Name          string
	Type          ParamType
	Options       []string // nil если не enum
	Unit          *string
	IsFilterable  bool
	IsRequired    bool
	SortOrder     int
}

type Brand struct {
	ID         int64
	CategoryID int64
	Name       string
	Country    *string
}

type Scale struct {
	ID    int64
	Value string
}

type Model struct {
	ID            int64
	UserID        int64
	CategoryID    int64
	SubcategoryID int64
	BrandID       int64
	ScaleID       int64
	Name          string
	Description   *string
	Parameters    map[string]any // ключи — строковые id parameter_def
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type ModelImage struct {
	ID        int64
	ModelID   int64
	FilePath  string
	SortOrder int
	CreatedAt time.Time
}
