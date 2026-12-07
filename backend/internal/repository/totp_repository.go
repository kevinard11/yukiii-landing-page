package repository

import (
	"context"
	"errors"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TOTPRepository struct{ db *pgxpool.Pool }

func NewTOTPRepository(db *pgxpool.Pool) *TOTPRepository {
	return &TOTPRepository{db}
}

func (r *TOTPRepository) ChallengeUserID(ctx context.Context, digest string) (int64, error) {
	var id int64
	err := r.db.QueryRow(ctx, `SELECT user_id FROM public.user_totp WHERE challenge_hash=$1`, digest).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, models.ErrUserNotFound
	}
	return id, err
}

// WithState mengunci baris user sebelum membaca faktor. Replika berbeda memakai urutan lock yang sama.
func (r *TOTPRepository) WithState(ctx context.Context, id int64, passwordHash string, mutate func(*models.TOTPState) error) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var state models.TOTPState
	err = tx.QueryRow(ctx, `SELECT totp_required,totp_required_by_admin,totp_revision FROM public."user"
		WHERE user_id=$1 AND password_hash=$2 AND is_active AND NOT is_deleted FOR UPDATE`, id, passwordHash).
		Scan(&state.Required, &state.AdminRequired, &state.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrUserNotFound
	}
	if err != nil {
		return err
	}

	state.LastStep = -1
	err = tx.QueryRow(ctx, `SELECT secret_ciphertext,confirmed,last_step,recovery_hashes,challenge_hash,
		challenge_expires_at,attempts,attempt_window_started_at FROM public.user_totp WHERE user_id=$1`, id).
		Scan(&state.Ciphertext, &state.Confirmed, &state.LastStep, &state.RecoveryHashes, &state.ChallengeHash,
			&state.ChallengeExpires, &state.Attempts, &state.AttemptStarted)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	wasRequired, wasAdminRequired := state.Required, state.AdminRequired
	if err := mutate(&state); err != nil {
		return err
	}
	if state.Required != wasRequired || state.AdminRequired != wasAdminRequired {
		if err := updateTOTPPolicy(ctx, tx, id, state.Required, state.AdminRequired, state.Required != wasRequired); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	if len(state.Ciphertext) == 0 {
		return tx.Commit(ctx)
	}
	_, err = tx.Exec(ctx, `INSERT INTO public.user_totp
		(user_id,secret_ciphertext,confirmed,last_step,recovery_hashes,challenge_hash,challenge_expires_at,attempts,attempt_window_started_at)
		VALUES($1,$2,$3,$4,COALESCE($5::text[],'{}'::text[]),$6,$7,$8,$9)
		ON CONFLICT (user_id) DO UPDATE SET secret_ciphertext=EXCLUDED.secret_ciphertext,
		confirmed=EXCLUDED.confirmed,last_step=EXCLUDED.last_step,recovery_hashes=EXCLUDED.recovery_hashes,
		challenge_hash=EXCLUDED.challenge_hash,challenge_expires_at=EXCLUDED.challenge_expires_at,
		attempts=EXCLUDED.attempts,attempt_window_started_at=EXCLUDED.attempt_window_started_at,updated_at=now()`,
		id, state.Ciphertext, state.Confirmed, state.LastStep, state.RecoveryHashes,
		state.ChallengeHash, state.ChallengeExpires, state.Attempts, state.AttemptStarted)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *TOTPRepository) Users(ctx context.Context) ([]models.TOTPUser, error) {
	rows, err := r.db.Query(ctx, `SELECT u.user_id,u.username,r.role_name,u.totp_required,COALESCE(t.confirmed,FALSE),u.totp_required_by_admin
		FROM public."user" u JOIN public."role" r ON r.role_id=u.role_id AND NOT r.is_deleted
		LEFT JOIN public.user_totp t ON t.user_id=u.user_id
		WHERE NOT u.is_deleted ORDER BY u.username,u.user_id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.TOTPUser, error) {
		var user models.TOTPUser
		err := row.Scan(&user.UserID, &user.Username, &user.RoleName, &user.Required, &user.Enrolled, &user.AdminRequired)
		return user, err
	})
}

// Status membaca hanya metadata akun sendiri tanpa membocorkan secret atau kode pemulihan.
func (r *TOTPRepository) Status(ctx context.Context, id int64) (models.TOTPStatus, error) {
	var status models.TOTPStatus
	err := r.db.QueryRow(ctx, `SELECT u.totp_required,COALESCE(t.confirmed,FALSE),u.totp_required_by_admin
		FROM public."user" u LEFT JOIN public.user_totp t USING (user_id)
		WHERE u.user_id=$1 AND u.is_active AND NOT u.is_deleted`, id).
		Scan(&status.Required, &status.Enrolled, &status.AdminRequired)
	if errors.Is(err, pgx.ErrNoRows) {
		return status, models.ErrUserNotFound
	}
	return status, err
}

// SetPolicy dari RBAC mewajibkan TOTP atau menonaktifkan faktor pengguna.
func (r *TOTPRepository) SetPolicy(ctx context.Context, id int64, required bool) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var current, adminRequired bool
	err = tx.QueryRow(ctx, `SELECT totp_required,totp_required_by_admin FROM public."user"
		WHERE user_id=$1 AND NOT is_deleted FOR UPDATE`, id).Scan(&current, &adminRequired)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrUserNotFound
	}
	if err != nil || (current == required && adminRequired == required) {
		return err
	}
	if err := updateTOTPPolicy(ctx, tx, id, required, required, current != required); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Kebijakan baru dan pencabutan sesi berlaku dalam satu transaksi bersama lock akun.
func updateTOTPPolicy(ctx context.Context, tx pgx.Tx, id int64, required, adminRequired, resetFactor bool) error {
	if _, err := tx.Exec(ctx, `UPDATE public."user" SET totp_required=$2,totp_required_by_admin=$3,
		totp_revision=totp_revision+1,updated_at=now() WHERE user_id=$1`, id, required, adminRequired); err != nil {
		return err
	}
	query := `UPDATE public.user_totp SET challenge_hash=NULL,challenge_expires_at=NULL,updated_at=now() WHERE user_id=$1`
	if resetFactor {
		query = `DELETE FROM public.user_totp WHERE user_id=$1`
	}
	if _, err := tx.Exec(ctx, query, id); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE public.auth_sessions SET revoked_at=now(),updated_at=now()
		WHERE user_id=$1 AND revoked_at IS NULL`, id)
	return err
}
