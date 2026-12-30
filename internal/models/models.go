package models

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

type User struct {
	ID           uuid.UUID
	Username     string
	Phone        *string
	City         *string
	PasswordHash string
	Role         Role
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Category struct {
	ID        uuid.UUID
	Name      string
	Slug      string
	CreatedAt time.Time
}

type Subcategory struct {
	ID         uuid.UUID
	CategoryID uuid.UUID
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
	ID            uuid.UUID
	SubcategoryID uuid.UUID
	Name          string
	Type          ParamType
	Options       []string // nil если не enum
	Unit          *string
	IsFilterable  bool
	IsRequired    bool
	SortOrder     int
}

type Manufacturer struct {
	ID         uuid.UUID
	CategoryID uuid.UUID
	Name       string
	Country    *string
}

type Marque struct {
	ID         uuid.UUID
	CategoryID uuid.UUID
	Name       string
}

type Scale struct {
	ID    uuid.UUID
	Value string
	Ratio int
	Color string
}

type Model struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	CategoryID     uuid.UUID
	SubcategoryID  uuid.UUID
	ManufacturerID uuid.UUID
	MarqueID       *uuid.UUID
	ScaleID        uuid.UUID
	Name           string
	Description    *string
	Parameters     map[string]any
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type ModelImage struct {
	ID        uuid.UUID
	ModelID   uuid.UUID
	FilePath  string
	SortOrder int
	CreatedAt time.Time
}
