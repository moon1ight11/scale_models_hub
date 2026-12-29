package catalog_service

import (
	"context"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/parameter_repo"
	"scale_models_hub/internal/utils/validator"
	"strings"
)

func (s *CatalogService) ListCategories(ctx context.Context) ([]models.Category, error) {
	return s.categories.List(ctx)
}

func (s *CatalogService) ListSubcategories(ctx context.Context, categoryID int64) ([]models.Subcategory, error) {
	return s.subcategories.ListByCategory(ctx, categoryID)
}

func (s *CatalogService) ListParameters(ctx context.Context, subcategoryID int64) ([]models.ParameterDef, error) {
	return s.parameters.ListBySubcategory(ctx, subcategoryID)
}

func (s *CatalogService) ListBrands(ctx context.Context, categoryID int64) ([]models.Brand, error) {
	return s.brands.ListByCategory(ctx, categoryID)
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

func (s *CatalogService) UpdateCategory(ctx context.Context, id int64, in CategoryInput) (models.Category, error) {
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

func (s *CatalogService) DeleteCategory(ctx context.Context, id int64) error {
	if err := s.categories.Delete(ctx, id); err != nil {
		return mapConflict(err, "категория используется и не может быть удалена", nil)
	}
	return nil
}

func (s *CatalogService) CreateSubcategory(ctx context.Context, in SubcategoryInput) (models.Subcategory, error) {
	if in.CategoryID <= 0 {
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

func (s *CatalogService) UpdateSubcategory(ctx context.Context, id int64, in SubcategoryInput) (models.Subcategory, error) {
	var catID *int64
	if in.CategoryID > 0 {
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

func (s *CatalogService) DeleteSubcategory(ctx context.Context, id int64) error {
	if err := s.subcategories.Delete(ctx, id); err != nil {
		return mapConflict(err, "подкатегория используется и не может быть удалена", nil)
	}
	return nil
}

func (s *CatalogService) CreateParameter(ctx context.Context, in ParameterInput) (models.ParameterDef, error) {
	if in.SubcategoryID <= 0 {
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

func (s *CatalogService) UpdateParameter(ctx context.Context, id int64, in ParameterInput) (models.ParameterDef, error) {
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

	var subID *int64
	if in.SubcategoryID > 0 {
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

func (s *CatalogService) CreateBrand(ctx context.Context, in BrandInput) (models.Brand, error) {
	if in.CategoryID <= 0 {
		return models.Brand{}, apperr.Validation("category_id обязателен",
			map[string]any{"category_id": "required"})
	}
	if err := validator.Name(in.Name); err != nil {
		return models.Brand{}, err
	}
	if in.Country != nil && len(*in.Country) > 100 {
		return models.Brand{}, apperr.Validation("country: максимум 100 символов",
			map[string]any{"country": "length"})
	}
	b, err := s.brands.Create(ctx, in.CategoryID, strings.TrimSpace(in.Name),
		validator.NormalizeOptional(in.Country))
	if err != nil {
		return models.Brand{}, mapConflict(err, "марка уже есть в этой категории", nil)
	}
	return b, nil
}

func (s *CatalogService) UpdateBrand(ctx context.Context, id int64, in BrandInput) (models.Brand, error) {
	var catID *int64
	if in.CategoryID > 0 {
		// при смене категории — проверка согласованности с моделями
		n, err := s.brands.CountModelsWithDifferentCategory(ctx, id, in.CategoryID)
		if err != nil {
			return models.Brand{}, err
		}
		if n > 0 {
			return models.Brand{}, apperr.Conflict(
				"нельзя сменить категорию: марка используется в моделях другой категории")
		}
		catID = &in.CategoryID
	}

	var name *string
	if in.Name != "" {
		if err := validator.Name(in.Name); err != nil {
			return models.Brand{}, err
		}
		v := strings.TrimSpace(in.Name)
		name = &v
	}

	var country *string
	countrySet := false
	if in.Country != nil {
		if len(*in.Country) > 100 {
			return models.Brand{}, apperr.Validation("country: максимум 100 символов",
				map[string]any{"country": "length"})
		}
		countrySet = true
		country = validator.NormalizeOptional(in.Country)
	}

	b, err := s.brands.Update(ctx, id, catID, name, country, countrySet)
	if err != nil {
		return models.Brand{}, mapConflict(err, "марка уже есть в этой категории", nil)
	}
	return b, nil
}

func (s *CatalogService) DeleteBrand(ctx context.Context, id int64) error {
	if err := s.brands.Delete(ctx, id); err != nil {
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
	x, err := s.scales.Create(ctx, v)
	if err != nil {
		return models.Scale{}, mapConflict(err, "масштаб уже существует",
			map[string]any{"value": "taken"})
	}
	return x, nil
}

func (s *CatalogService) UpdateScale(ctx context.Context, id int64, in ScaleInput) (models.Scale, error) {
	v := strings.TrimSpace(in.Value)
	if v == "" || len(v) > 20 {
		return models.Scale{}, apperr.Validation("value: от 1 до 20 символов",
			map[string]any{"value": "length"})
	}
	x, err := s.scales.Update(ctx, id, v)
	if err != nil {
		return models.Scale{}, mapConflict(err, "масштаб уже существует",
			map[string]any{"value": "taken"})
	}
	return x, nil
}

func (s *CatalogService) DeleteScale(ctx context.Context, id int64) error {
	if err := s.scales.Delete(ctx, id); err != nil {
		return mapConflict(err, "масштаб используется и не может быть удалён", nil)
	}
	return nil
}
