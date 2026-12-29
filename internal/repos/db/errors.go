package db

import (
	"errors"
	"scale_models_hub/internal/apperr"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func MapPgError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return apperr.NotFound("запись не найдена")
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique_violation
			return apperr.Conflict("запись уже существует")
		case "23503": // foreign_key_violation
			return apperr.Conflict("запись используется и не может быть удалена")
		case "23514": // check_violation
			return apperr.Validation("нарушено ограничение данных", nil)
		}
	}
	return err
}
