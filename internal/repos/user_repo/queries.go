package user_repo

import (
	"context"
	"fmt"
	"scale_models_hub/internal/models"
	"scale_models_hub/internal/repos/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *UserRepository) Create(ctx context.Context, u models.User) (models.User, error) {
	const q = `
        INSERT INTO users (username, phone, city, password_hash, role)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING ` + selectCols

	role := u.Role
	if role == "" {
		role = models.RoleUser
	}

	rw, err := scan(r.q.QueryRow(ctx, q,
		u.Username, u.Phone, u.City, u.PasswordHash, string(role)))
	if err != nil {
		return models.User{}, db.MapPgError(fmt.Errorf("user create: %w", err))
	}
	return rw.toDomain(), nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (models.User, error) {
	const q = `SELECT ` + selectCols + ` FROM users WHERE id = $1`
	rw, err := scan(r.q.QueryRow(ctx, q, id))
	if err != nil {
		return models.User{}, db.MapPgError(fmt.Errorf("user get by id: %w", err))
	}
	return rw.toDomain(), nil
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (models.User, error) {
	const q = `SELECT ` + selectCols + ` FROM users WHERE lower(username) = lower($1)`
	rw, err := scan(r.q.QueryRow(ctx, q, username))
	if err != nil {
		return models.User{}, db.MapPgError(fmt.Errorf("user get by username: %w", err))
	}
	return rw.toDomain(), nil
}

func (r *UserRepository) ExistsByUsername(ctx context.Context, username string, excludeID *uuid.UUID) (bool, error) {
	const q = `
        SELECT EXISTS (
            SELECT 1 FROM users
            WHERE lower(username) = lower($1) AND ($2::uuid IS NULL OR id <> $2)
        )`
	var exists bool
	if err := r.q.QueryRow(ctx, q, username, excludeID).Scan(&exists); err != nil {
		return false, db.MapPgError(fmt.Errorf("user exists by username: %w", err))
	}
	return exists, nil
}

func (r *UserRepository) UpdateProfile(ctx context.Context, id uuid.UUID, username, phone, city *string) (models.User, error) {
	const q = `
        UPDATE users
        SET username = COALESCE($2, username),
            phone    = CASE WHEN $3::boolean THEN NULLIF($4, '') ELSE phone END,
            city     = CASE WHEN $5::boolean THEN NULLIF($6, '') ELSE city END
        WHERE id = $1
        RETURNING ` + selectCols

	var phoneSet, citySet bool
	var phoneVal, cityVal *string
	if phone != nil {
		phoneSet = true
		phoneVal = phone
	}
	if city != nil {
		citySet = true
		cityVal = city
	}

	rw, err := scan(r.q.QueryRow(ctx, q, id, username, phoneSet, phoneVal, citySet, cityVal))
	if err != nil {
		return models.User{}, db.MapPgError(fmt.Errorf("user update profile: %w", err))
	}
	return rw.toDomain(), nil
}

func (r *UserRepository) UpdatePassword(ctx context.Context, id uuid.UUID, hash string) error {
	tag, err := r.q.Exec(ctx,
		`UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1`, id, hash)
	if err != nil {
		return db.MapPgError(fmt.Errorf("user update password: %w", err))
	}
	if tag.RowsAffected() == 0 {
		return db.MapPgError(fmt.Errorf("user update password: %w", pgx.ErrNoRows))
	}
	return nil
}

func (r *UserRepository) CountUsers(ctx context.Context) (int64, error) {
	var n int64
	if err := r.q.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
		return 0, db.MapPgError(fmt.Errorf("count users: %w", err))
	}
	return n, nil
}

func (r *UserRepository) StatsTotal(ctx context.Context, userID *uuid.UUID) (int64, error) {
	var n int64
	if err := r.q.QueryRow(ctx,
		`SELECT COUNT(*) FROM models WHERE ($1::uuid IS NULL OR user_id = $1)`, userID,
	).Scan(&n); err != nil {
		return 0, db.MapPgError(fmt.Errorf("stats total: %w", err))
	}
	return n, nil
}

func (r *UserRepository) StatsByCategory(ctx context.Context, userID *uuid.UUID) ([]CategoryCount, error) {
	const q = `
        SELECT c.id, c.name, COUNT(*)
        FROM models m
        JOIN categories c ON c.id = m.category_id
        WHERE ($1::uuid IS NULL OR m.user_id = $1)
        GROUP BY c.id, c.name
        ORDER BY COUNT(*) DESC, c.name`
	rows, err := r.q.Query(ctx, q, userID)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("stats by category: %w", err))
	}
	defer rows.Close()

	var out []CategoryCount
	for rows.Next() {
		var x CategoryCount
		if err := rows.Scan(&x.CategoryID, &x.CategoryName, &x.Count); err != nil {
			return nil, fmt.Errorf("stats by category scan: %w", err)
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *UserRepository) StatsBySubcategory(ctx context.Context, userID *uuid.UUID) ([]SubcategoryCount, error) {
	const q = `
        SELECT s.id, s.name, c.name, COUNT(*)
        FROM models m
        JOIN subcategories s ON s.id = m.subcategory_id
        JOIN categories c    ON c.id = s.category_id
        WHERE ($1::uuid IS NULL OR m.user_id = $1)
        GROUP BY s.id, s.name, c.name
        ORDER BY COUNT(*) DESC, s.name`
	rows, err := r.q.Query(ctx, q, userID)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("stats by subcategory: %w", err))
	}
	defer rows.Close()

	var out []SubcategoryCount
	for rows.Next() {
		var x SubcategoryCount
		if err := rows.Scan(&x.SubcategoryID, &x.SubcategoryName, &x.CategoryName, &x.Count); err != nil {
			return nil, fmt.Errorf("stats by subcategory scan: %w", err)
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *UserRepository) StatsByScale(ctx context.Context, userID *uuid.UUID) ([]ScaleCount, error) {
	const q = `
        SELECT sc.id, sc.value, COUNT(*)
        FROM models m
        JOIN scales sc ON sc.id = m.scale_id
        WHERE ($1::uuid IS NULL OR m.user_id = $1)
        GROUP BY sc.id, sc.value
        ORDER BY COUNT(*) DESC, sc.value`
	rows, err := r.q.Query(ctx, q, userID)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("stats by scale: %w", err))
	}
	defer rows.Close()

	var out []ScaleCount
	for rows.Next() {
		var x ScaleCount
		if err := rows.Scan(&x.ScaleID, &x.ScaleValue, &x.Count); err != nil {
			return nil, fmt.Errorf("stats by scale scan: %w", err)
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *UserRepository) StatsByYear(ctx context.Context, userID *uuid.UUID) ([]YearCount, error) {
	const q = `
        SELECT EXTRACT(YEAR FROM created_at)::int, COUNT(*)
        FROM models
        WHERE ($1::uuid IS NULL OR user_id = $1)
        GROUP BY 1
        ORDER BY 1`
	rows, err := r.q.Query(ctx, q, userID)
	if err != nil {
		return nil, db.MapPgError(fmt.Errorf("stats by year: %w", err))
	}
	defer rows.Close()

	var out []YearCount
	for rows.Next() {
		var x YearCount
		if err := rows.Scan(&x.Year, &x.Count); err != nil {
			return nil, fmt.Errorf("stats by year scan: %w", err)
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
