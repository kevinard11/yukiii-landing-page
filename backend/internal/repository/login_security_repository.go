package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// LoginSecurityRepository membaca dan mengubah data login security di PostgreSQL.
type LoginSecurityRepository struct {
	db *pgxpool.Pool
}

// NewLoginSecurityRepository membuat login security repository dan menyiapkan dependency yang dibutuhkan.
func NewLoginSecurityRepository(db *pgxpool.Pool) *LoginSecurityRepository {
	return &LoginSecurityRepository{db: db}
}

// GetAccountLoginState Mengambil jumlah gagal login dan status lock akun.
func (r *LoginSecurityRepository) GetAccountLoginState(ctx context.Context, userID int64) (models.AccountLoginState, error) {
	state, err := scanAccountLoginState(r.db.QueryRow(ctx, `
		SELECT failed_attempts, window_started_at, is_locked, locked_at, lock_expires_at
		FROM public.user_login_security
		WHERE user_id = $1 AND is_deleted=FALSE
	`, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.AccountLoginState{}, nil
	}
	if err != nil {
		return models.AccountLoginState{}, fmt.Errorf("query account login state: %w", err)
	}
	return state, nil
}

// RecordLoginFailure Mencatat login gagal dan menerapkan lock saat batas percobaan tercapai.
func (r *LoginSecurityRepository) RecordLoginFailure(ctx context.Context, userID int64, username string) (models.LoginFailureOutcome, error) {
	// Mulai transaksi agar perubahan terkait dapat di-commit bersama atau di-rollback bersama.
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return models.LoginFailureOutcome{}, fmt.Errorf("begin failed login transaction: %w", err)
	}
	// Rollback membersihkan transaksi bila fungsi keluar sebelum commit; setelah commit tidak ada perubahan lagi.
	defer tx.Rollback(ctx)

	var policy models.LoginSecurityPolicy
	if err := tx.QueryRow(ctx, `
		SELECT max_failed_attempts, failure_window_minutes, lock_duration_minutes
		FROM public.login_security_policy WHERE policy_id = 1 AND is_deleted=FALSE FOR SHARE
	`).Scan(&policy.MaxFailedAttempts, &policy.FailureWindowMinutes, &policy.LockDurationMinutes); err != nil {
		return models.LoginFailureOutcome{}, fmt.Errorf("read login security policy: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO public.user_login_security (user_id)
		VALUES ($1) ON CONFLICT (user_id) DO NOTHING
	`, userID); err != nil {
		return models.LoginFailureOutcome{}, fmt.Errorf("initialize account login state: %w", err)
	}
	state, err := scanAccountLoginState(tx.QueryRow(ctx, `
		SELECT failed_attempts, window_started_at, is_locked, locked_at, lock_expires_at
		FROM public.user_login_security WHERE user_id = $1 AND is_deleted=FALSE FOR UPDATE
	`, userID))
	if err != nil {
		return models.LoginFailureOutcome{}, fmt.Errorf("lock account login state: %w", err)
	}
	if state.IsLocked {
		// Commit menerapkan seluruh perubahan transaksi sebagai satu unit.
		if err := tx.Commit(ctx); err != nil {
			return models.LoginFailureOutcome{}, fmt.Errorf("commit locked login state: %w", err)
		}
		return models.LoginFailureOutcome{State: state, MaxFailedAttempts: policy.MaxFailedAttempts, FailureWindowMinutes: policy.FailureWindowMinutes}, nil
	}

	now := time.Now().UTC()
	window := time.Duration(policy.FailureWindowMinutes) * time.Minute
	if state.WindowStartedAt == nil || now.Sub(*state.WindowStartedAt) >= window {
		state.FailedAttempts = 0
		state.WindowStartedAt = &now
	}
	state.FailedAttempts++
	state.IsLocked = state.FailedAttempts >= policy.MaxFailedAttempts
	state.LockedAt = nil
	state.LockExpiresAt = nil
	if state.IsLocked {
		state.LockedAt = &now
		lockExpiresAt := now.Add(time.Duration(policy.LockDurationMinutes) * time.Minute)
		state.LockExpiresAt = &lockExpiresAt
	}
	if _, err := tx.Exec(ctx, `
		UPDATE public.user_login_security
		SET failed_attempts = $2,
		    window_started_at = $3,
		    last_failed_at = $4,
		    is_locked = $5,
		    locked_at = $6,
		    lock_expires_at = $7,
		    unlocked_at = NULL,
		    unlocked_by_user_id = NULL
		WHERE user_id = $1 AND is_deleted=FALSE
	`, userID, state.FailedAttempts, state.WindowStartedAt, now, state.IsLocked, state.LockedAt, state.LockExpiresAt); err != nil {
		return models.LoginFailureOutcome{}, fmt.Errorf("update failed login state: %w", err)
	}
	if state.IsLocked {
		message := fmt.Sprintf("Akun %s dikunci setelah %d kegagalan login dalam %d menit.", username, state.FailedAttempts, policy.FailureWindowMinutes)
		if err := insertSecurityNotifications(ctx, tx, userID, nil, "account_locked", "Akun terkunci", message); err != nil {
			return models.LoginFailureOutcome{}, fmt.Errorf("create account lock notification: %w", err)
		}
	}
	// Commit menerapkan seluruh perubahan transaksi sebagai satu unit.
	if err := tx.Commit(ctx); err != nil {
		return models.LoginFailureOutcome{}, fmt.Errorf("commit failed login state: %w", err)
	}
	return models.LoginFailureOutcome{State: state, MaxFailedAttempts: policy.MaxFailedAttempts, FailureWindowMinutes: policy.FailureWindowMinutes}, nil
}

// RecordSuccessfulLogin Menghapus hitungan gagal login setelah autentikasi berhasil.
func (r *LoginSecurityRepository) RecordSuccessfulLogin(ctx context.Context, userID int64) error {
	// Mulai transaksi agar perubahan terkait dapat di-commit bersama atau di-rollback bersama.
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin successful login transaction: %w", err)
	}
	// Rollback membersihkan transaksi bila fungsi keluar sebelum commit; setelah commit tidak ada perubahan lagi.
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		INSERT INTO public.user_login_security (user_id)
		VALUES ($1) ON CONFLICT (user_id) DO NOTHING
	`, userID); err != nil {
		return fmt.Errorf("initialize account login state: %w", err)
	}
	var isLocked bool
	var lockExpiresAt *time.Time
	var username string
	if err := tx.QueryRow(ctx, `
		SELECT security.is_locked, security.lock_expires_at, account_user.username
		FROM public.user_login_security security
		JOIN public."user" AS account_user ON account_user.user_id = security.user_id
		WHERE security.user_id = $1 AND security.is_deleted=FALSE AND account_user.is_deleted=FALSE FOR UPDATE OF security
	`, userID).Scan(&isLocked, &lockExpiresAt, &username); err != nil {
		return fmt.Errorf("read account lock state: %w", err)
	}
	if isLocked && (lockExpiresAt == nil || time.Now().UTC().Before(*lockExpiresAt)) {
		return models.ErrAccountLocked
	}
	if _, err := tx.Exec(ctx, `
		UPDATE public.user_login_security
		SET failed_attempts = 0, window_started_at = NULL, last_failed_at = NULL,
		    is_locked = FALSE, locked_at = NULL, lock_expires_at = NULL,
		    unlocked_at = CASE WHEN is_locked THEN CURRENT_TIMESTAMP ELSE unlocked_at END,
		    unlocked_by_user_id = NULL
		WHERE user_id = $1 AND is_deleted=FALSE
	`, userID); err != nil {
		return fmt.Errorf("reset failed login state: %w", err)
	}
	if isLocked {
		message := fmt.Sprintf("Masa penguncian akun %s telah berakhir dan akun terbuka kembali saat login.", username)
		if err := insertSecurityNotifications(ctx, tx, userID, nil, "account_unlocked", "Akun terbuka kembali", message); err != nil {
			return fmt.Errorf("create automatic account unlock notification: %w", err)
		}
	}
	// Commit menerapkan seluruh perubahan transaksi sebagai satu unit.
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit successful login state: %w", err)
	}
	return nil
}

// GetLoginSecurityPolicy Mengambil aturan batas gagal login dan durasi lock.
func (r *LoginSecurityRepository) GetLoginSecurityPolicy(ctx context.Context) (models.LoginSecurityPolicy, error) {
	var policy models.LoginSecurityPolicy
	err := r.db.QueryRow(ctx, `
		SELECT max_failed_attempts, failure_window_minutes, lock_duration_minutes, created_at, updated_at
		FROM public.login_security_policy WHERE policy_id = 1 AND is_deleted=FALSE
	`).Scan(&policy.MaxFailedAttempts, &policy.FailureWindowMinutes, &policy.LockDurationMinutes, &policy.CreatedAt, &policy.UpdatedAt)
	if err != nil {
		return models.LoginSecurityPolicy{}, fmt.Errorf("query login security policy: %w", err)
	}
	return policy, nil
}

// UpdateLoginSecurityPolicy Menyimpan perubahan aturan keamanan login.
func (r *LoginSecurityRepository) UpdateLoginSecurityPolicy(ctx context.Context, policy models.LoginSecurityPolicy) (models.LoginSecurityPolicy, error) {
	var updated models.LoginSecurityPolicy
	err := r.db.QueryRow(ctx, `
		UPDATE public.login_security_policy
		SET max_failed_attempts = $1,
		    failure_window_minutes = $2,
		    lock_duration_minutes = $3
		WHERE policy_id = 1 AND is_deleted=FALSE
		RETURNING max_failed_attempts, failure_window_minutes, lock_duration_minutes, created_at, updated_at
	`, policy.MaxFailedAttempts, policy.FailureWindowMinutes, policy.LockDurationMinutes).Scan(
		&updated.MaxFailedAttempts, &updated.FailureWindowMinutes, &updated.LockDurationMinutes, &updated.CreatedAt, &updated.UpdatedAt,
	)
	if err != nil {
		return models.LoginSecurityPolicy{}, fmt.Errorf("update login security policy: %w", err)
	}
	return updated, nil
}

// ListLockedAccounts Mengambil daftar akun yang sedang terkunci.
func (r *LoginSecurityRepository) ListLockedAccounts(ctx context.Context) ([]models.LockedAccount, error) {
	scope := models.RequestAccessScope(ctx)
	owner, scopeArgs := ownerPredicate(ctx, "u.user_id", 1, 2)
	rows, err := r.db.Query(ctx, `
		SELECT u.user_id, u.username, state.failed_attempts, state.locked_at, state.lock_expires_at, state.updated_at
		FROM public.user_login_security state
	JOIN public."user" u ON u.user_id = state.user_id
	JOIN public.role role ON role.role_id=u.role_id
	WHERE state.is_locked AND state.is_deleted=FALSE AND u.is_deleted=FALSE AND role.is_deleted=FALSE AND `+owner+`
	ORDER BY state.locked_at DESC, u.user_id
	`, append([]any{scope.ActorID}, scopeArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("query locked accounts: %w", err)
	}
	// Tutup hasil query agar cursor dan koneksi database dapat digunakan kembali.
	defer rows.Close()

	accounts := make([]models.LockedAccount, 0)
	for rows.Next() {
		var account models.LockedAccount
		if err := rows.Scan(&account.UserID, &account.Username, &account.FailedAttempts, &account.LockedAt, &account.LockExpiresAt, &account.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan locked account: %w", err)
		}
		accounts = append(accounts, account)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate locked accounts: %w", err)
	}
	return accounts, nil
}

// UnlockAccount Membuka lock akun dan mencatat admin yang melakukannya.
func (r *LoginSecurityRepository) UnlockAccount(ctx context.Context, userID, adminID int64, adminUsername string) error {
	// Mulai transaksi agar perubahan terkait dapat di-commit bersama atau di-rollback bersama.
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin unlock account transaction: %w", err)
	}
	// Rollback membersihkan transaksi bila fungsi keluar sebelum commit; setelah commit tidak ada perubahan lagi.
	defer tx.Rollback(ctx)

	// Cakupan diperiksa di transaksi yang sama sebelum akun diubah.
	scope := models.RequestAccessScope(ctx)
	owner, scopeArgs := ownerPredicate(ctx, "user_id", 2, 3)
	args := append([]any{userID, scope.ActorID}, scopeArgs...)
	var username string
	if err := tx.QueryRow(ctx, `SELECT username FROM public."user" WHERE user_id=$1 AND NOT is_deleted AND `+owner+` FOR UPDATE`, args...).Scan(&username); errors.Is(err, pgx.ErrNoRows) {
		return models.ErrUserNotFound
	} else if err != nil {
		return fmt.Errorf("load locked account: %w", err)
	}
	var isLocked bool
	if err := tx.QueryRow(ctx, `
		SELECT is_locked FROM public.user_login_security WHERE user_id = $1 AND is_deleted=FALSE FOR UPDATE
	`, userID).Scan(&isLocked); errors.Is(err, pgx.ErrNoRows) {
		return models.ErrAccountNotLocked
	} else if err != nil {
		return fmt.Errorf("read account lock state: %w", err)
	}
	if !isLocked {
		return models.ErrAccountNotLocked
	}
	if _, err := tx.Exec(ctx, `
		UPDATE public.user_login_security
		SET failed_attempts = 0,
		    window_started_at = NULL,
		    last_failed_at = NULL,
		    is_locked = FALSE,
		    locked_at = NULL,
		    lock_expires_at = NULL,
		    unlocked_at = CURRENT_TIMESTAMP,
		    unlocked_by_user_id = $2
		WHERE user_id = $1 AND is_deleted=FALSE
	`, userID, adminID); err != nil {
		return fmt.Errorf("unlock account: %w", err)
	}
	message := fmt.Sprintf("Admin %s membuka kunci akun %s secara manual.", adminUsername, username)
	if err := insertSecurityNotifications(ctx, tx, userID, &adminID, "account_unlocked", "Akun dibuka oleh admin", message); err != nil {
		return fmt.Errorf("create account unlock notification: %w", err)
	}
	// Commit menerapkan seluruh perubahan transaksi sebagai satu unit.
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit account unlock: %w", err)
	}
	return nil
}

// insertSecurityNotifications Membuat notifikasi keamanan bagi penerima terkait.
func insertSecurityNotifications(ctx context.Context, tx pgx.Tx, userID int64, actorUserID *int64, eventType, title, message string) error {
	const insert = `
		INSERT INTO public.notifications
			(recipient_user_id, actor_user_id, related_user_id, event_type, title, message, entity_type, entity_id)
		VALUES ($1, $2, $3, $4, $5, $6, 'user', $3)
	`
	if _, err := tx.Exec(ctx, insert, userID, actorUserID, userID, eventType, title, message); err != nil {
		return fmt.Errorf("notify account owner: %w", err)
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO public.notifications
			(recipient_user_id, actor_user_id, related_user_id, event_type, title, message, entity_type, entity_id)
		SELECT admin.user_id, $2, $1, $3, $4, $5, 'user', $1
		FROM public."user" admin
		JOIN public.role role ON role.role_id = admin.role_id
		WHERE role.role_name = 'admin' AND admin.is_active AND admin.is_deleted=FALSE AND role.is_deleted=FALSE AND admin.user_id <> $1
	`, userID, actorUserID, eventType, title, message)
	return err
}

// loginStateScanner menyimpan state yang dibutuhkan fitur login status scanner.
type loginStateScanner interface {
	Scan(dest ...any) error
}

// scanAccountLoginState Memetakan hasil query ke model status keamanan login.
func scanAccountLoginState(row loginStateScanner) (models.AccountLoginState, error) {
	var state models.AccountLoginState
	err := row.Scan(&state.FailedAttempts, &state.WindowStartedAt, &state.IsLocked, &state.LockedAt, &state.LockExpiresAt)
	return state, err
}
