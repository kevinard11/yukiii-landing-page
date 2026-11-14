package repository

import (
	"context"
	"errors"
	"fmt"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetAllUser(ctx context.Context) ([]models.User, error) {
	rows, err := r.db.Query(ctx, `
		SELECT user_id, username, created_at, updated_at, is_active
		FROM public."user"
		ORDER BY user_id
	`)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		var user models.User
		if err := rows.Scan(
			&user.UserID,
			&user.Username,
			&user.CreatedAt,
			&user.UpdatedAt,
			&user.IsActive,
		); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return users, nil
}

func (r *UserRepository) GetCredentialsByUsername(ctx context.Context, username string) (models.UserCredentials, error) {
	var credentials models.UserCredentials
	err := r.db.QueryRow(ctx, `
		SELECT user_id, username, password_hash, created_at, updated_at, is_active
		FROM public."user"
		WHERE username = $1
	`, username).Scan(
		&credentials.User.UserID,
		&credentials.User.Username,
		&credentials.PasswordHash,
		&credentials.User.CreatedAt,
		&credentials.User.UpdatedAt,
		&credentials.User.IsActive,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.UserCredentials{}, models.ErrUserNotFound
	}
	if err != nil {
		return models.UserCredentials{}, fmt.Errorf("query user credentials: %w", err)
	}

	return credentials, nil
}
