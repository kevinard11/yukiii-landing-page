package business

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"example.com/starter/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
)

var ErrPasswordResetMailDelivery = errors.New("gagal mengirim email reset password")

// passwordRepository menetapkan operasi penyimpanan data yang dibutuhkan lapisan pemanggil.
type passwordRepository interface {
	GetCredentialsByID(ctx context.Context, userID int64) (models.UserCredentials, error)
	GetUserByEmail(ctx context.Context, email string) (models.User, error)
	StorePasswordResetToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error
	DeactivatePasswordResetToken(ctx context.Context, tokenHash string) error
	ConsumePasswordResetToken(ctx context.Context, tokenHash, passwordHash string) error
	UpdatePasswordHash(ctx context.Context, userID int64, passwordHash string) error
}

// passwordResetMailer menyimpan state yang dibutuhkan fitur password reset mailer.
type passwordResetMailer interface {
	SendPasswordReset(to, resetURL string) error
}

// PasswordService menjalankan use case dan aturan bisnis fitur password.
type PasswordService struct {
	users    passwordRepository
	mailer   passwordResetMailer
	resetURL string
	tokenTTL time.Duration
}

// NewPasswordService membuat password service dan menyiapkan dependency yang dibutuhkan.
func NewPasswordService(users passwordRepository, mailer passwordResetMailer, resetURL string) *PasswordService {
	return &PasswordService{
		users:    users,
		mailer:   mailer,
		resetURL: resetURL,
		tokenTTL: time.Hour,
	}
}

// ChangePassword Memeriksa password saat ini sebelum menyimpan hash password baru.
func (s *PasswordService) ChangePassword(ctx context.Context, userID int64, currentPassword, newPassword string) error {
	if userID <= 0 || currentPassword == "" {
		return ErrInvalidUserInput
	}
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	credentials, err := s.users.GetCredentialsByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(credentials.PasswordHash), []byte(currentPassword)); err != nil {
		return ErrInvalidCredentials
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}
	return s.users.UpdatePasswordHash(ctx, userID, string(hash))
}

// RequestPasswordReset Membuat token reset sekali pakai dan mengirim URL reset ke email.
func (s *PasswordService) RequestPasswordReset(ctx context.Context, email string) error {
	user, err := s.users.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if errors.Is(err, models.ErrUserNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if s.mailer == nil {
		return ErrPasswordResetMailDelivery
	}

	randomToken := make([]byte, 32)
	if _, err := rand.Read(randomToken); err != nil {
		return fmt.Errorf("generate reset token: %w", err)
	}
	plainToken := base64.RawURLEncoding.EncodeToString(randomToken)
	tokenHash := hashResetToken(plainToken)
	if err := s.users.StorePasswordResetToken(ctx, user.UserID, tokenHash, time.Now().Add(s.tokenTTL)); err != nil {
		return err
	}

	resetURL, err := url.Parse(s.resetURL)
	if err != nil || (resetURL.Scheme != "http" && resetURL.Scheme != "https") || resetURL.Host == "" {
		_ = s.users.DeactivatePasswordResetToken(ctx, tokenHash)
		return fmt.Errorf("PASSWORD_RESET_URL tidak valid")
	}
	query := resetURL.Query()
	query.Set("token", plainToken)
	resetURL.RawQuery = query.Encode()
	if err := s.mailer.SendPasswordReset(user.Email, resetURL.String()); err != nil {
		_ = s.users.DeactivatePasswordResetToken(ctx, tokenHash)
		return fmt.Errorf("%w: %v", ErrPasswordResetMailDelivery, err)
	}
	return nil
}

// ResetPassword Memvalidasi token reset lalu mengganti password secara atomik.
func (s *PasswordService) ResetPassword(ctx context.Context, token, newPassword string) error {
	if token == "" {
		return ErrInvalidUserInput
	}
	if err := ValidatePassword(newPassword); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash reset password: %w", err)
	}
	return s.users.ConsumePasswordResetToken(ctx, hashResetToken(token), string(hash))
}

// hashResetToken menjalankan hash reset token sesuai aturan bisnis aplikasi.
func hashResetToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
