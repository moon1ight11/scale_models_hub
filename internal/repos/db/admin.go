package db

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func EnsureAdmin(ctx context.Context, pool *pgxpool.Pool, username, password string) error {
	if strings.TrimSpace(username) == "" || strings.TrimSpace(password) == "" {
		return fmt.Errorf("ensure admin: ADMIN_USERNAME and ADMIN_PASSWORD must be set")
	}

	var exists bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM users WHERE role = 'admin')`,
	).Scan(&exists); err != nil {
		return fmt.Errorf("ensure admin: check existing: %w", err)
	}
	if exists {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return fmt.Errorf("ensure admin: hash password: %w", err)
	}

	_, err = pool.Exec(ctx,
		`INSERT INTO users (username, password_hash, role)
         VALUES ($1, $2, 'admin')`,
		username, string(hash),
	)
	if err != nil {
		return MapPgError(fmt.Errorf("ensure admin: insert: %w", err))
	}
	return nil
}
