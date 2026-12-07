package repository

import (
	"context"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthSessionRepository struct {
	db *pgxpool.Pool
}

func NewAuthSessionRepository(db *pgxpool.Pool) *AuthSessionRepository {
	return &AuthSessionRepository{db: db}
}

// Create mengunci baris user supaya perubahan password dan pembuatan sesi berjalan berurutan.
func (r *AuthSessionRepository) Create(ctx context.Context, userID int64, passwordHash string, totpRevision int64, session models.AuthSession) (bool, error) {
	result, err := r.db.Exec(ctx, `
		WITH verified AS (
			SELECT user_id FROM public."user"
			WHERE user_id = $1 AND password_hash = $2 AND totp_revision = $7 AND is_active AND NOT is_deleted
			FOR UPDATE
		)
		INSERT INTO public.auth_sessions (user_id, session_id, user_agent, source_ip, expires_at)
		SELECT user_id, $3::text::uuid, $4, $5, $6 FROM verified
	`, userID, passwordHash, session.ID, session.UserAgent, session.SourceIP, session.ExpiresAt, totpRevision)
	return result.RowsAffected() == 1, err
}

const activeSession = `revoked_at IS NULL AND NOT is_deleted AND expires_at > CURRENT_TIMESTAMP`

// Check menyimpan waktu aktivitas paling sering satu kali per menit untuk mengurangi penulisan.
func (r *AuthSessionRepository) Check(ctx context.Context, userID int64, id string) (bool, error) {
	var active bool
	err := r.db.QueryRow(ctx, `
		WITH touched AS (
			UPDATE public.auth_sessions
			SET last_seen_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
			WHERE user_id = $1 AND session_id = $2::text::uuid AND `+activeSession+`
			  AND last_seen_at < CURRENT_TIMESTAMP - interval '1 minute'
			RETURNING session_id
		)
		SELECT EXISTS (SELECT 1 FROM touched) OR EXISTS (
			SELECT 1 FROM public.auth_sessions
			WHERE user_id = $1 AND session_id = $2::text::uuid AND `+activeSession+`
		)
	`, userID, id).Scan(&active)
	return active, err
}

func (r *AuthSessionRepository) List(ctx context.Context, userID int64) ([]models.AuthSession, error) {
	rows, err := r.db.Query(ctx, `
		SELECT session_id::text, user_agent, source_ip, created_at, last_seen_at, expires_at
		FROM public.auth_sessions WHERE user_id = $1 AND `+activeSession+`
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sessions := make([]models.AuthSession, 0)
	for rows.Next() {
		var session models.AuthSession
		if err := rows.Scan(&session.ID, &session.UserAgent, &session.SourceIP, &session.CreatedAt, &session.LastSeenAt, &session.ExpiresAt); err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}
	return sessions, rows.Err()
}

// Revoke membatasi perubahan pada pemilik sesi, termasuk saat ID sesi dikirim klien.
func (r *AuthSessionRepository) Revoke(ctx context.Context, userID int64, id string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE public.auth_sessions SET revoked_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $1 AND (NULLIF($2, '')::uuid IS NULL OR session_id = NULLIF($2, '')::uuid)
		  AND `+activeSession, userID, id)
	return err
}
