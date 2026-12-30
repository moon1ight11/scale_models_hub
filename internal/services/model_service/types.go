package model_service

import "github.com/google/uuid"

type CreateInput struct {
	UserID         uuid.UUID
	CategoryID     uuid.UUID
	SubcategoryID  uuid.UUID
	ManufacturerID uuid.UUID
	MarqueID       *uuid.UUID
	ScaleID        uuid.UUID
	Name           string
	Description    *string
	Parameters     map[string]any // ключи — строковые id parameter_def (uuid) как в БД
}

type UpdateInput struct {
	CategoryID     *uuid.UUID
	SubcategoryID  *uuid.UUID
	ManufacturerID *uuid.UUID
	MarqueID       *uuid.UUID
	MarqueSet      bool // true — применить MarqueID (даже если nil → очистка)
	ScaleID        *uuid.UUID
	Name           *string
	Description    *string // nil = не менять; "" = очистить; иначе значение
	Parameters     map[string]any
}
