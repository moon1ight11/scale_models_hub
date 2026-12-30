package user_service

import (
	"context"
	"errors"
	"fmt"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/utils/validator"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func (s *UserService) Me(ctx context.Context, userID uuid.UUID) (models.User, error) {
	u, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return models.User{}, err
	}
	return u, nil
}

func (s *UserService) UpdateMe(ctx context.Context, userID uuid.UUID, in UpdateInput) (models.User, error) {
	var username *string
	if in.Username != nil {
		u := strings.TrimSpace(*in.Username)
		if err := validator.Username(u); err != nil {
			return models.User{}, err
		}
		exists, err := s.users.ExistsByUsername(ctx, u, &userID)
		if err != nil {
			return models.User{}, err
		}
		if exists {
			return models.User{}, apperr.Conflict("username уже занят").
				WithDetails(map[string]any{"username": "taken"})
		}
		username = &u
	}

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

func (s *UserService) ChangePassword(ctx context.Context, userID uuid.UUID, in ChangePasswordInput) error {
	u, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.CurrentPassword)); err != nil {
		return apperr.Validation("неверный текущий пароль",
			map[string]any{"current_password": "invalid"})
	}
	if err := validator.Password(in.NewPassword); err != nil {
		return err
	}
	if in.NewPassword != in.ConfirmPassword {
		return apperr.Validation("пароли не совпадают",
			map[string]any{"confirm_password": "mismatch"})
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcryptCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	return s.users.UpdatePassword(ctx, userID, string(hash))
}

func (s *UserService) Stats(ctx context.Context, userID uuid.UUID) (Stats, error) {
	return s.stats(ctx, &userID)
}

func (s *UserService) GlobalStats(ctx context.Context) (Stats, error) {
	st, err := s.stats(ctx, nil)
	if err != nil {
		return Stats{}, err
	}
	totalUsers, err := s.users.CountUsers(ctx)
	if err != nil {
		return Stats{}, err
	}
	st.TotalUsers = totalUsers
	return st, nil
}

func (s *UserService) stats(ctx context.Context, userID *uuid.UUID) (Stats, error) {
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
