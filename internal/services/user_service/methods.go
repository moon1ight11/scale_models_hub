package user_service

import (
	"context"
	"errors"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/utils/validator"
	"strings"
)

func (s *UserService) Me(ctx context.Context, userID int64) (models.User, error) {
	u, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return models.User{}, err
	}
	return u, nil
}

func (s *UserService) UpdateMe(ctx context.Context, userID int64, in UpdateInput) (models.User, error) {
	// username
	var username *string
	if in.Username != nil {
		u := strings.TrimSpace(*in.Username)
		if err := validator.Username(u); err != nil {
			return models.User{}, err
		}
		exists, err := s.users.ExistsByUsername(ctx, u, userID)
		if err != nil {
			return models.User{}, err
		}
		if exists {
			return models.User{}, apperr.Conflict("username уже занят").
				WithDetails(map[string]any{"username": "taken"})
		}
		username = &u
	}

	// phone
	var phone *string
	if in.Phone != nil {
		p := strings.TrimSpace(*in.Phone)
		if p != "" {
			if err := validator.Phone(p); err != nil {
				return models.User{}, err
			}
		}
		phone = &p
	}

	// city
	var city *string
	if in.City != nil {
		c := strings.TrimSpace(*in.City)
		if c != "" {
			if err := validator.City(c); err != nil {
				return models.User{}, err
			}
		}
		city = &c
	}

	u, err := s.users.UpdateProfile(ctx, userID, username, phone, city)
	if err != nil {
		var appErr *apperr.AppError
		if errors.As(err, &appErr) && appErr.Code == apperr.CodeConflict {
			return models.User{}, apperr.Conflict("username уже занят").
				WithDetails(map[string]any{"username": "taken"})
		}
		return models.User{}, err
	}
	return u, nil
}

func (s *UserService) Stats(ctx context.Context, userID int64) (Stats, error) {
	total, err := s.users.StatsTotal(ctx, userID)
	if err != nil {
		return Stats{}, err
	}
	byCat, err := s.users.StatsByCategory(ctx, userID)
	if err != nil {
		return Stats{}, err
	}
	bySub, err := s.users.StatsBySubcategory(ctx, userID)
	if err != nil {
		return Stats{}, err
	}
	byScale, err := s.users.StatsByScale(ctx, userID)
	if err != nil {
		return Stats{}, err
	}
	byYear, err := s.users.StatsByYear(ctx, userID)
	if err != nil {
		return Stats{}, err
	}
	return Stats{
		TotalModels:   total,
		ByCategory:    byCat,
		BySubcategory: bySub,
		ByScale:       byScale,
		ByYear:        byYear,
	}, nil
}
