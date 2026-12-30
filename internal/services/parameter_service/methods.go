package parameter_service

import (
	"context"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/db"
	"scale_models_hub/internal/repos/model_repo"
	"scale_models_hub/internal/repos/parameter_repo"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *ParameterService) DeleteParameter(ctx context.Context, id uuid.UUID) (int64, error) {
	var affected int64
	err := db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		paramRepo := parameter_repo.NewParametersRepository(tx)
		modelRepo := model_repo.NewModelRepository(tx)

		def, err := paramRepo.GetByID(ctx, id)
		if err != nil {
			return err
		}

		key := def.ID.String()
		affected, err = modelRepo.RemoveParameterKey(ctx, def.SubcategoryID, key)
		if err != nil {
			return err
		}

		if err := paramRepo.Delete(ctx, id); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return affected, nil
}

func (s *ParameterService) CheckTypeChangeAllowed(ctx context.Context, id uuid.UUID, newType models.ParamType) error {
	def, err := s.parameters.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if def.Type == newType {
		return nil
	}
	key := def.ID.String()
	n, err := s.models.CountModelsWithParameterKey(ctx, key)
	if err != nil {
		return err
	}
	if n > 0 {
		return apperr.Conflict("нельзя сменить тип параметра: есть модели с этим параметром").
			WithDetails(map[string]any{"models_count": n})
	}
	return nil
}
