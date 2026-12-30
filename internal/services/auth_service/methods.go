package auth_service

import (
	"context"
	"errors"
	"fmt"
	"scale_models_hub/internal/apperr"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/utils/validator"

	"golang.org/x/crypto/bcrypt"
)

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (models.User, string, error) {
	if err := validator.Username(in.Username); err != nil {
		return models.User{}, "", err
	}
	if err := validator.Password(in.Password); err != nil {
		return models.User{}, "", err
	}
	if in.Password != in.ConfirmPassword {
		return models.User{}, "", apperr.Validation("пароли не совпадают",
			map[string]any{"confirm_password": "mismatch"})
	}

	phone := validator.NormalizeOptional(in.Phone)
	city := validator.NormalizeOptional(in.City)
	if phone != nil {
		if err := validator.Phone(*phone); err != nil {
			return models.User{}, "", err
		}
	}
	if city != nil {
		if err := validator.City(*city); err != nil {
			return models.User{}, "", err
		}
	}

	exists, err := s.users.ExistsByUsername(ctx, in.Username, nil)
	if err != nil {
		return models.User{}, "", err
	}
	if exists {
		return models.User{}, "", apperr.Conflict("username уже занят").
			WithDetails(map[string]any{"username": "taken"})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcryptCost)
	if err != nil {
		return models.User{}, "", fmt.Errorf("hash password: %w", err)
	}

	user, err := s.users.Create(ctx, models.User{
		Username:     in.Username,
		Phone:        phone,
		City:         city,
		PasswordHash: string(hash),
		Role:         models.RoleUser,
	})
	if err != nil {
		var appErr *apperr.AppError
		if errors.As(err, &appErr) && appErr.Code == apperr.CodeConflict {
			return models.User{}, "", apperr.Conflict("username уже занят").
				WithDetails(map[string]any{"username": "taken"})
		}
		return models.User{}, "", err
	}

	token, err := s.IssueToken(user)
	if err != nil {
		return models.User{}, "", fmt.Errorf("issue token: %w", err)
	}
	return user, token, nil
}

func (s *AuthService) Login(ctx context.Context, in LoginInput) (models.User, string, error) {
	user, err := s.users.GetByUsername(ctx, in.Username)
	if err != nil {
		var appErr *apperr.AppError
		if errors.As(err, &appErr) && appErr.Code == apperr.CodeNotFound {
			return models.User{}, "", apperr.Unauthorized("неверный username или пароль")
		}
		return models.User{}, "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		return models.User{}, "", apperr.Unauthorized("неверный username или пароль")
	}

	token, err := s.IssueToken(user)
	if err != nil {
		return models.User{}, "", fmt.Errorf("issue token: %w", err)
	}
	return user, token, nil
}
