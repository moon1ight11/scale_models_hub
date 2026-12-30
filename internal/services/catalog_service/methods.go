package catalog_service

import (
	"context"
	"strings"

	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/parameter_repo"
	"scale_models_hub/internal/utils/validator"

	"github.com/google/uuid"
)

func (s *CatalogService) ListCategories(ctx context.Context) ([]models.Category, error) {
	return s.categories.List(ctx)
}

func (s *CatalogService) ListSubcategories(ctx context.Context, categoryID uuid.UUID) ([]models.Subcategory, error) {
	return s.subcategories.ListByCategory(ctx, categoryID)
}

func (s *CatalogService) ListParameters(ctx context.Context, subcategoryID uuid.UUID) ([]models.ParameterDef, error) {
	return s.parameters.ListBySubcategory(ctx, subcategoryID)
}

func (s *CatalogService) ListManufacturers(ctx context.Context, categoryID uuid.UUID) ([]models.Manufacturer, error) {
	return s.manufacturers.ListByCategory(ctx, categoryID)
}

func (s *CatalogService) ListMarques(ctx context.Context, categoryID uuid.UUID) ([]models.Marque, error) {
	return s.marques.ListByCategory(ctx, categoryID)
}

func (s *CatalogService) ListScales(ctx context.Context) ([]models.Scale, error) {
	return s.scales.List(ctx)
}

func (s *CatalogService) CreateCategory(ctx context.Context, in CategoryInput) (models.Category, error) {
	if err := validator.Name(in.Name); err != nil {
		return models.Category{}, err
	}
	if err := validator.Slug(in.Slug); err != nil {
		return models.Category{}, err
	}
	c, err := s.categories.Create(ctx, strings.TrimSpace(in.Name), strings.TrimSpace(in.Slug))
	if err != nil {
		return models.Category{}, mapConflict(err, "slug уже занят", map[string]any{"slug": "taken"})
	}
	return c, nil
}

func (s *CatalogService) UpdateCategory(ctx context.Context, id uuid.UUID, in CategoryInput) (models.Category, error) {
	var name, slug *string
	if in.Name != "" {
		if err := validator.Name(in.Name); err != nil {
			return models.Category{}, err
		}
		v := strings.TrimSpace(in.Name)
		name = &v
	}
	if in.Slug != "" {
		if err := validator.Slug(in.Slug); err != nil {
			return models.Category{}, err
		}
		v := strings.TrimSpace(in.Slug)
		slug = &v
	}
	c, err := s.categories.Update(ctx, id, name, slug)
	if err != nil {
		return models.Category{}, mapConflict(err, "slug уже занят", map[string]any{"slug": "taken"})
	}
	return c, nil
}

func (s *CatalogService) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	if err := s.categories.Delete(ctx, id); err != nil {
		return mapConflict(err, "категория используется и не может быть удалена", nil)
	}
	return nil
}

func (s *CatalogService) CreateSubcategory(ctx context.Context, in SubcategoryInput) (models.Subcategory, error) {
	if in.CategoryID == uuid.Nil {
		return models.Subcategory{}, apperr.Validation("category_id обязателен",
			map[string]any{"category_id": "required"})
	}
	if err := validator.Name(in.Name); err != nil {
		return models.Subcategory{}, err
	}
	if err := validator.Slug(in.Slug); err != nil {
		return models.Subcategory{}, err
	}
	x, err := s.subcategories.Create(ctx, in.CategoryID,
		strings.TrimSpace(in.Name), strings.TrimSpace(in.Slug))
	if err != nil {
		return models.Subcategory{}, mapConflict(err, "slug уже занят или категория не найдена", nil)
	}
	return x, nil
}

func (s *CatalogService) UpdateSubcategory(ctx context.Context, id uuid.UUID, in SubcategoryInput) (models.Subcategory, error) {
	var catID *uuid.UUID
	if in.CategoryID != uuid.Nil {
		catID = &in.CategoryID
	}
	var name, slug *string
	if in.Name != "" {
		if err := validator.Name(in.Name); err != nil {
			return models.Subcategory{}, err
		}
		v := strings.TrimSpace(in.Name)
		name = &v
	}
	if in.Slug != "" {
		if err := validator.Slug(in.Slug); err != nil {
			return models.Subcategory{}, err
		}
		v := strings.TrimSpace(in.Slug)
		slug = &v
	}
	x, err := s.subcategories.Update(ctx, id, catID, name, slug)
	if err != nil {
		return models.Subcategory{}, mapConflict(err, "slug уже занят", map[string]any{"slug": "taken"})
	}
	return x, nil
}

func (s *CatalogService) DeleteSubcategory(ctx context.Context, id uuid.UUID) error {
	if err := s.subcategories.Delete(ctx, id); err != nil {
		return mapConflict(err, "подкатегория используется и не может быть удалена", nil)
	}
	return nil
}

func (s *CatalogService) CreateParameter(ctx context.Context, in ParameterInput) (models.ParameterDef, error) {
	if in.SubcategoryID == uuid.Nil {
		return models.ParameterDef{}, apperr.Validation("subcategory_id обязателен",
			map[string]any{"subcategory_id": "required"})
	}
	if err := validator.Name(in.Name); err != nil {
		return models.ParameterDef{}, err
	}
	if err := validateParamType(in.Type); err != nil {
		return models.ParameterDef{}, err
	}
	if err := validateOptions(in.Type, in.Options); err != nil {
		return models.ParameterDef{}, err
	}
	if in.Unit != nil && len(*in.Unit) > 50 {
		return models.ParameterDef{}, apperr.Validation("unit: максимум 50 символов",
			map[string]any{"unit": "length"})
	}

	isFilterable := true
	if in.IsFilterable != nil {
		isFilterable = *in.IsFilterable
	}
	isRequired := true
	if in.IsRequired != nil {
		isRequired = *in.IsRequired
	}
	sortOrder := 0
	if in.SortOrder != nil {
		sortOrder = *in.SortOrder
	}

	var opts []string
	if in.Type == models.ParamEnum {
		opts = in.Options
	}

	x, err := s.parameters.Create(ctx, parameter_repo.CreateInput{
		SubcategoryID: in.SubcategoryID,
		Name:          strings.TrimSpace(in.Name),
		Type:          in.Type,
		Options:       opts,
		Unit:          validator.NormalizeOptional(in.Unit),
		IsFilterable:  isFilterable,
		IsRequired:    isRequired,
		SortOrder:     sortOrder,
	})
	if err != nil {
		return models.ParameterDef{}, mapConflict(err, "подкатегория не найдена", nil)
	}
	return x, nil
}

func (s *CatalogService) UpdateParameter(ctx context.Context, id uuid.UUID, in ParameterInput) (models.ParameterDef, error) {
	var name *string
	if in.Name != "" {
		if err := validator.Name(in.Name); err != nil {
			return models.ParameterDef{}, err
		}
		v := strings.TrimSpace(in.Name)
		name = &v
	}

	var typ *models.ParamType
	if in.Type != "" {
		if err := validateParamType(in.Type); err != nil {
			return models.ParameterDef{}, err
		}
		typ = &in.Type
	}

	var options *[]string
	if in.Options != nil {
		t := in.Type
		if t == "" {
			// тип не передан — берём текущий
			cur, err := s.parameters.GetByID(ctx, id)
			if err != nil {
				return models.ParameterDef{}, err
			}
			t = cur.Type
		}
		if err := validateOptions(t, in.Options); err != nil {
			return models.ParameterDef{}, err
		}
		options = &in.Options
	}

	var unit *string
	unitSet := false
	if in.Unit != nil {
		if len(*in.Unit) > 50 {
			return models.ParameterDef{}, apperr.Validation("unit: максимум 50 символов",
				map[string]any{"unit": "length"})
		}
		unitSet = true
		unit = validator.NormalizeOptional(in.Unit) // может стать nil → очистка
	}

	var subID *uuid.UUID
	if in.SubcategoryID != uuid.Nil {
		subID = &in.SubcategoryID
	}

	if typ != nil && *typ != models.ParamEnum && options == nil {
		empty := []string{}
		options = &empty
	}

	x, err := s.parameters.Update(ctx, id, parameter_repo.UpdateInput{
		SubcategoryID: subID,
		Name:          name,
		Type:          typ,
		Options:       options,
		Unit:          unit,
		UnitSet:       unitSet,
		IsFilterable:  in.IsFilterable,
		IsRequired:    in.IsRequired,
		SortOrder:     in.SortOrder,
	})
	if err != nil {
		return models.ParameterDef{}, mapConflict(err, "ошибка обновления параметра", nil)
	}
	return x, nil
}

func (s *CatalogService) CreateManufacturer(ctx context.Context, in ManufacturerInput) (models.Manufacturer, error) {
	if in.CategoryID == uuid.Nil {
		return models.Manufacturer{}, apperr.Validation("category_id обязателен",
			map[string]any{"category_id": "required"})
	}
	if err := validator.Name(in.Name); err != nil {
		return models.Manufacturer{}, err
	}
	if in.Country != nil && len(*in.Country) > 100 {
		return models.Manufacturer{}, apperr.Validation("country: максимум 100 символов",
			map[string]any{"country": "length"})
	}
	b, err := s.manufacturers.Create(ctx, in.CategoryID, strings.TrimSpace(in.Name),
		validator.NormalizeOptional(in.Country))
	if err != nil {
		return models.Manufacturer{}, mapConflict(err, "производитель уже есть в этой категории", nil)
	}
	return b, nil
}

func (s *CatalogService) UpdateManufacturer(ctx context.Context, id uuid.UUID, in ManufacturerInput) (models.Manufacturer, error) {
	var catID *uuid.UUID
	if in.CategoryID != uuid.Nil {
		// при смене категории — проверка согласованности с моделями
		n, err := s.manufacturers.CountModelsWithDifferentCategory(ctx, id, in.CategoryID)
		if err != nil {
			return models.Manufacturer{}, err
		}
		if n > 0 {
			return models.Manufacturer{}, apperr.Conflict(
				"нельзя сменить категорию: производитель используется в моделях другой категории")
		}
		catID = &in.CategoryID
	}

	var name *string
	if in.Name != "" {
		if err := validator.Name(in.Name); err != nil {
			return models.Manufacturer{}, err
		}
		v := strings.TrimSpace(in.Name)
		name = &v
	}

	var country *string
	countrySet := false
	if in.Country != nil {
		if len(*in.Country) > 100 {
			return models.Manufacturer{}, apperr.Validation("country: максимум 100 символов",
				map[string]any{"country": "length"})
		}
		countrySet = true
		country = validator.NormalizeOptional(in.Country)
	}

	b, err := s.manufacturers.Update(ctx, id, catID, name, country, countrySet)
	if err != nil {
		return models.Manufacturer{}, mapConflict(err, "производитель уже есть в этой категории", nil)
	}
	return b, nil
}

func (s *CatalogService) DeleteManufacturer(ctx context.Context, id uuid.UUID) error {
	if err := s.manufacturers.Delete(ctx, id); err != nil {
		return mapConflict(err, "производитель используется и не может быть удалён", nil)
	}
	return nil
}

func (s *CatalogService) CreateMarque(ctx context.Context, in MarqueInput) (models.Marque, error) {
	if in.CategoryID == uuid.Nil {
		return models.Marque{}, apperr.Validation("category_id обязателен",
			map[string]any{"category_id": "required"})
	}
	if err := validator.Name(in.Name); err != nil {
		return models.Marque{}, err
	}
	m, err := s.marques.Create(ctx, in.CategoryID, strings.TrimSpace(in.Name))
	if err != nil {
		return models.Marque{}, mapConflict(err, "марка уже есть в этой категории", nil)
	}
	return m, nil
}

func (s *CatalogService) UpdateMarque(ctx context.Context, id uuid.UUID, in MarqueInput) (models.Marque, error) {
	var catID *uuid.UUID
	if in.CategoryID != uuid.Nil {
		n, err := s.marques.CountModelsWithDifferentCategory(ctx, id, in.CategoryID)
		if err != nil {
			return models.Marque{}, err
		}
		if n > 0 {
			return models.Marque{}, apperr.Conflict(
				"нельзя сменить категорию: марка используется в моделях другой категории")
		}
		catID = &in.CategoryID
	}

	var name *string
	if in.Name != "" {
		if err := validator.Name(in.Name); err != nil {
			return models.Marque{}, err
		}
		v := strings.TrimSpace(in.Name)
		name = &v
	}

	m, err := s.marques.Update(ctx, id, catID, name)
	if err != nil {
		return models.Marque{}, mapConflict(err, "марка уже есть в этой категории", nil)
	}
	return m, nil
}

func (s *CatalogService) DeleteMarque(ctx context.Context, id uuid.UUID) error {
	if err := s.marques.Delete(ctx, id); err != nil {
		return mapConflict(err, "марка используется и не может быть удалена", nil)
	}
	return nil
}

func (s *CatalogService) CreateScale(ctx context.Context, in ScaleInput) (models.Scale, error) {
	v := strings.TrimSpace(in.Value)
	if v == "" || len(v) > 20 {
		return models.Scale{}, apperr.Validation("value: от 1 до 20 символов",
			map[string]any{"value": "length"})
	}
	color, err := normalizeColor(in.Color)
	if err != nil {
		return models.Scale{}, err
	}
	x, err := s.scales.Create(ctx, v, parseRatio(v), color)
	if err != nil {
		return models.Scale{}, mapConflict(err, "масштаб уже существует",
			map[string]any{"value": "taken"})
	}
	return x, nil
}

func (s *CatalogService) UpdateScale(ctx context.Context, id uuid.UUID, in ScaleInput) (models.Scale, error) {
	v := strings.TrimSpace(in.Value)
	if v == "" || len(v) > 20 {
		return models.Scale{}, apperr.Validation("value: от 1 до 20 символов",
			map[string]any{"value": "length"})
	}
	color, err := normalizeColor(in.Color)
	if err != nil {
		return models.Scale{}, err
	}
	x, err := s.scales.Update(ctx, id, v, parseRatio(v), color)
	if err != nil {
		return models.Scale{}, mapConflict(err, "масштаб уже существует",
			map[string]any{"value": "taken"})
	}
	return x, nil
}

func (s *CatalogService) DeleteScale(ctx context.Context, id uuid.UUID) error {
	if err := s.scales.Delete(ctx, id); err != nil {
		return mapConflict(err, "масштаб используется и не может быть удалён", nil)
	}
	return nil
}
