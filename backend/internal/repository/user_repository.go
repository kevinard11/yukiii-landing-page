package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

const userSelect = `
	SELECT u.user_id, u.username, u.email, r.role_id, r.role_name, r.role_description,
	       u.created_at, u.updated_at, u.is_active,
	       COALESCE(p.hobbies, ''), COALESCE(p.phone, ''), COALESCE(p.job, '')
	FROM public."user" AS u
	JOIN public."role" AS r ON r.role_id = u.role_id
	LEFT JOIN public.profile AS p ON p.user_id = u.user_id
`

func (r *UserRepository) GetAllUser(ctx context.Context) ([]models.User, error) {
	rows, err := r.db.Query(ctx, userSelect+` ORDER BY u.user_id`)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, userID int64) (models.User, error) {
	return scanUser(r.db.QueryRow(ctx, userSelect+` WHERE u.user_id = $1`, userID))
}

func (r *UserRepository) GetUserByUsername(ctx context.Context, username string) (models.User, error) {
	return scanUser(r.db.QueryRow(ctx, userSelect+` WHERE u.username = $1`, username))
}

func (r *UserRepository) GetCredentialsByLogin(ctx context.Context, identifier string) (models.UserCredentials, error) {
	var credentials models.UserCredentials
	err := r.db.QueryRow(ctx, `
		SELECT u.user_id, u.username, u.email, r.role_id, r.role_name, r.role_description, u.password_hash,
		       u.created_at, u.updated_at, u.is_active
		FROM public."user" AS u
	JOIN public."role" AS r ON r.role_id = u.role_id
		WHERE u.username = $1 OR LOWER(u.email) = $2
		ORDER BY CASE WHEN LOWER(u.email) = $2 THEN 0 ELSE 1 END
		LIMIT 1
	`, identifier, strings.ToLower(identifier)).Scan(
		&credentials.User.UserID,
		&credentials.User.Username,
		&credentials.User.Email,
		&credentials.User.Role.RoleID,
		&credentials.User.Role.RoleName,
		&credentials.User.Role.RoleDescription,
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

func (r *UserRepository) GetCredentialsByID(ctx context.Context, userID int64) (models.UserCredentials, error) {
	var credentials models.UserCredentials
	err := r.db.QueryRow(ctx, `
		SELECT u.user_id, u.username, u.email, r.role_id, r.role_name, r.role_description, u.password_hash,
		       u.created_at, u.updated_at, u.is_active
		FROM public."user" AS u
		JOIN public."role" AS r ON r.role_id = u.role_id
		WHERE u.user_id = $1
	`, userID).Scan(
		&credentials.User.UserID,
		&credentials.User.Username,
		&credentials.User.Email,
		&credentials.User.Role.RoleID,
		&credentials.User.Role.RoleName,
		&credentials.User.Role.RoleDescription,
		&credentials.PasswordHash,
		&credentials.User.CreatedAt,
		&credentials.User.UpdatedAt,
		&credentials.User.IsActive,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.UserCredentials{}, models.ErrUserNotFound
	}
	if err != nil {
		return models.UserCredentials{}, fmt.Errorf("query user credentials by id: %w", err)
	}
	return credentials, nil
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	user, err := scanUser(r.db.QueryRow(ctx, userSelect+` WHERE LOWER(u.email) = $1`, strings.ToLower(email)))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, models.ErrUserNotFound
	}
	return user, err
}

func (r *UserRepository) CreateUser(
	ctx context.Context,
	username, email, passwordHash, roleName string,
	profile models.Profile,
) (models.User, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return models.User{}, fmt.Errorf("begin create user: %w", err)
	}
	defer tx.Rollback(ctx)

	var role models.Role
	if err := tx.QueryRow(ctx, `
		SELECT role_id, role_name, role_description
		FROM public."role"
		WHERE role_name = $1
	`, roleName).Scan(&role.RoleID, &role.RoleName, &role.RoleDescription); err != nil {
		return models.User{}, fmt.Errorf("find role: %w", err)
	}

	var user models.User
	err = tx.QueryRow(ctx, `
		INSERT INTO public."user" (username, email, password_hash, role_id)
		VALUES ($1, $2, $3, $4)
		RETURNING user_id, username, email, created_at, updated_at, is_active
	`, username, email, passwordHash, role.RoleID).Scan(
		&user.UserID,
		&user.Username,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.IsActive,
	)
	if err != nil {
		return models.User{}, mapUniqueViolation(err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO public.profile (user_id, hobbies, phone, job)
		VALUES ($1, $2, $3, $4)
	`, user.UserID, profile.Hobbies, profile.Phone, profile.Job); err != nil {
		return models.User{}, fmt.Errorf("create user profile: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return models.User{}, fmt.Errorf("commit create user: %w", err)
	}

	user.Role = role
	user.Profile = &profile
	return user, nil
}

func (r *UserRepository) UpdateUser(
	ctx context.Context,
	userID int64,
	username, email, passwordHash *string,
) (models.User, error) {
	_, err := r.db.Exec(ctx, `
		UPDATE public."user"
		SET username = COALESCE($2, username),
		    email = COALESCE($3, email),
		    password_hash = COALESCE($4, password_hash),
		    updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $1
	`, userID, username, email, passwordHash)
	if err != nil {
		return models.User{}, mapUniqueViolation(err)
	}
	return r.GetUserByID(ctx, userID)
}

func (r *UserRepository) UpdatePasswordHash(ctx context.Context, userID int64, passwordHash string) error {
	commandTag, err := r.db.Exec(ctx, `
		UPDATE public."user" SET password_hash = $2, updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $1
	`, userID, passwordHash)
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	if commandTag.RowsAffected() == 0 {
		return models.ErrUserNotFound
	}
	return nil
}

func (r *UserRepository) StorePasswordResetToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin store reset token: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		UPDATE public.password_reset_tokens
		SET is_active = FALSE, updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $1 AND is_active
	`, userID); err != nil {
		return fmt.Errorf("deactivate previous reset tokens: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO public.password_reset_tokens (token_hash, user_id, expires_at)
		VALUES ($1, $2, $3)
	`, tokenHash, userID, expiresAt); err != nil {
		return fmt.Errorf("store reset token: %w", err)
	}
	return tx.Commit(ctx)
}

func (r *UserRepository) DeactivatePasswordResetToken(ctx context.Context, tokenHash string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE public.password_reset_tokens
		SET is_active = FALSE, updated_at = CURRENT_TIMESTAMP
		WHERE token_hash = $1 AND is_active
	`, tokenHash)
	if err != nil {
		return fmt.Errorf("deactivate reset token: %w", err)
	}
	return nil
}

func (r *UserRepository) ConsumePasswordResetToken(ctx context.Context, tokenHash, passwordHash string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin confirm reset: %w", err)
	}
	defer tx.Rollback(ctx)

	var userID int64
	var isActive, isUnexpired bool
	err = tx.QueryRow(ctx, `
		SELECT user_id, is_active, expires_at > CURRENT_TIMESTAMP
		FROM public.password_reset_tokens
		WHERE token_hash = $1
		FOR UPDATE
	`, tokenHash).Scan(&userID, &isActive, &isUnexpired)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrInvalidPasswordResetToken
	}
	if err != nil {
		return fmt.Errorf("find reset token: %w", err)
	}
	if !isActive {
		return models.ErrInvalidPasswordResetToken
	}
	if !isUnexpired {
		if _, err := tx.Exec(ctx, `
			UPDATE public.password_reset_tokens
			SET is_active = FALSE, updated_at = CURRENT_TIMESTAMP
			WHERE token_hash = $1
		`, tokenHash); err != nil {
			return fmt.Errorf("deactivate expired reset token: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit expired reset token: %w", err)
		}
		return models.ErrInvalidPasswordResetToken
	}

	if _, err := tx.Exec(ctx, `
		UPDATE public.password_reset_tokens
		SET is_active = FALSE, used_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE token_hash = $1
	`, tokenHash); err != nil {
		return fmt.Errorf("mark reset token used: %w", err)
	}

	commandTag, err := tx.Exec(ctx, `
		UPDATE public."user" SET password_hash = $2, updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $1
	`, userID, passwordHash)
	if err != nil {
		return fmt.Errorf("set reset password: %w", err)
	}
	if commandTag.RowsAffected() == 0 {
		return models.ErrUserNotFound
	}
	return tx.Commit(ctx)
}

func scanUser(row pgx.Row) (models.User, error) {
	var user models.User
	var profile models.Profile
	err := row.Scan(
		&user.UserID,
		&user.Username,
		&user.Email,
		&user.Role.RoleID,
		&user.Role.RoleName,
		&user.Role.RoleDescription,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.IsActive,
		&profile.Hobbies,
		&profile.Phone,
		&profile.Job,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, models.ErrUserNotFound
		}
		return models.User{}, err
	}
	user.Profile = &profile
	return user, nil
}

func mapUniqueViolation(err error) error {
	var pgError *pgconn.PgError
	if errors.As(err, &pgError) && pgError.Code == "23505" {
		return models.ErrUserAlreadyExists
	}
	return fmt.Errorf("database user operation: %w", err)
}
