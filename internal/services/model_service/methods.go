package model_service

import (
	"context"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/db"
	"scale_models_hub/internal/repos/model_image_repo"
	"scale_models_hub/internal/repos/model_repo"
	"scale_models_hub/internal/utils/validator"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *ModelService) List(ctx context.Context, f model_repo.ListFilter) ([]model_repo.ModelWithRefs, int64, error) {
	return s.models.List(ctx, f)
}

func (s *ModelService) GetByID(ctx context.Context, id uuid.UUID) (model_repo.ModelWithRefs, error) {
	return s.models.GetByID(ctx, id)
}

func (s *ModelService) Create(ctx context.Context, in CreateInput) (models.Model, error) {
	if err := s.validateRefs(ctx, in.CategoryID, in.SubcategoryID, in.ManufacturerID, in.MarqueID); err != nil {
		return models.Model{}, err
	}
	if err := validator.ModelName(in.Name); err != nil {
		return models.Model{}, err
	}
	if in.Description != nil {
		if err := validator.Description(*in.Description); err != nil {
			return models.Model{}, err
		}
	}

	defs, err := s.params.ListBySubcategory(ctx, in.SubcategoryID)
	if err != nil {
		return models.Model{}, err
	}
	cleaned, err := validateParameters(defs, in.Parameters)
	if err != nil {
		return models.Model{}, err
	}

	desc := validator.NormalizeOptional(in.Description)

	m, err := s.models.Create(ctx, model_repo.CreateInput{
		UserID:         in.UserID,
		CategoryID:     in.CategoryID,
		SubcategoryID:  in.SubcategoryID,
		ManufacturerID: in.ManufacturerID,
		MarqueID:       in.MarqueID,
		ScaleID:        in.ScaleID,
		Name:           strings.TrimSpace(in.Name),
		Description:    desc,
		Parameters:     cleaned,
	})
	if err != nil {
		return models.Model{}, err
	}
	return m, nil
}

func (s *ModelService) Update(ctx context.Context, modelID, actorID uuid.UUID, isAdmin bool, in UpdateInput) (models.Model, error) {
	cur, err := s.models.GetByID(ctx, modelID)
	if err != nil {
		return models.Model{}, err
	}
	if !isAdmin && cur.Model.UserID != actorID {
		return models.Model{}, apperr.Forbidden("нет прав на редактирование этой модели")
	}

	newCat := cur.Model.CategoryID
	if in.CategoryID != nil {
		newCat = *in.CategoryID
	}
	newSub := cur.Model.SubcategoryID
	if in.SubcategoryID != nil {
		newSub = *in.SubcategoryID
	}
	newManufacturer := cur.Model.ManufacturerID
	if in.ManufacturerID != nil {
		newManufacturer = *in.ManufacturerID
	}
	newMarque := cur.Model.MarqueID
	if in.MarqueSet {
		newMarque = in.MarqueID
	}

	if err := s.validateRefs(ctx, newCat, newSub, newManufacturer, newMarque); err != nil {
		return models.Model{}, err
	}

	if in.Name != nil {
		if err := validator.ModelName(*in.Name); err != nil {
			return models.Model{}, err
		}
	}
	if in.Description != nil {
		if err := validator.Description(*in.Description); err != nil {
			return models.Model{}, err
		}
	}

	subChanged := in.SubcategoryID != nil && *in.SubcategoryID != cur.Model.SubcategoryID
	var cleaned map[string]any
	if subChanged {
		if in.Parameters == nil {
			return models.Model{}, apperr.Validation(
				"при смене подкатегории необходимо передать parameters",
				map[string]any{"parameters": "required_on_subcategory_change"})
		}
		defs, err := s.params.ListBySubcategory(ctx, newSub)
		if err != nil {
			return models.Model{}, err
		}
		cleaned, err = validateParameters(defs, in.Parameters)
		if err != nil {
			return models.Model{}, err
		}
	} else if in.Parameters != nil {
		// subcategory та же, но parameters переданы — валидируем под текущую
		defs, err := s.params.ListBySubcategory(ctx, newSub)
		if err != nil {
			return models.Model{}, err
		}
		cleaned, err = validateParameters(defs, in.Parameters)
		if err != nil {
			return models.Model{}, err
		}
	}

	var desc *string
	if in.Description != nil {
		d := strings.TrimSpace(*in.Description)
		desc = &d
	}

	m, err := s.models.Update(ctx, modelID, model_repo.UpdateInput{
		CategoryID:     in.CategoryID,
		SubcategoryID:  in.SubcategoryID,
		ManufacturerID: in.ManufacturerID,
		MarqueID:       in.MarqueID,
		MarqueSet:      in.MarqueSet,
		ScaleID:        in.ScaleID,
		Name:           in.Name,
		Description:    desc,
		Parameters:     cleaned,
	})
	if err != nil {
		return models.Model{}, err
	}
	return m, nil
}

func (s *ModelService) Delete(ctx context.Context, modelID, actorID uuid.UUID, isAdmin bool) ([]string, error) {
	ownerID, err := s.models.GetOwnerID(ctx, modelID)
	if err != nil {
		return nil, err
	}
	if !isAdmin && ownerID != actorID {
		return nil, apperr.Forbidden("нет прав на удаление этой модели")
	}

	var paths []string
	err = db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		imgRepo := model_image_repo.NewModelImageRepository(tx)
		modelRepo := model_repo.NewModelRepository(tx)

		p, err := imgRepo.DeleteByModelID(ctx, modelID)
		if err != nil {
			return err
		}
		paths = p

		if err := modelRepo.Delete(ctx, modelID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return paths, nil
}
