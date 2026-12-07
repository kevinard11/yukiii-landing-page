package business

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"example.com/starter/backend/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("email/username atau password salah")
	ErrAccountLocked      = models.ErrAccountLocked
)

// authUserRepository menetapkan operasi penyimpanan data yang dibutuhkan lapisan pemanggil.
type authUserRepository interface {
	GetCredentialsByLogin(ctx context.Context, identifier string) (models.UserCredentials, error)
	GetCredentialsByID(context.Context, int64) (models.UserCredentials, error)
}

// authSecurityRepository menetapkan operasi penyimpanan data yang dibutuhkan lapisan pemanggil.
type authSecurityRepository interface {
	GetAccountLoginState(ctx context.Context, userID int64) (models.AccountLoginState, error)
	RecordLoginFailure(ctx context.Context, userID int64, username string) (models.LoginFailureOutcome, error)
	RecordSuccessfulLogin(ctx context.Context, userID int64) error
}

type sessionCreator interface {
	Create(context.Context, int64, string, int64, models.AuthSession) (bool, error)
}

// AuthService menjalankan use case dan aturan bisnis fitur auth.
type AuthService struct {
	users     authUserRepository
	security  authSecurityRepository
	jwtSecret []byte
	tokenTTL  time.Duration
	sessions  sessionCreator
	totp      *TOTPService
}

// AuthTokenLifetime is shared with the browser session cookie expiration.
const AuthTokenLifetime = 24 * time.Hour

// NewAuthService membuat auth service dan menyiapkan dependency yang dibutuhkan.
func NewAuthService(users authUserRepository, security authSecurityRepository, jwtSecret string, sessions sessionCreator, totp *TOTPService) *AuthService {
	return &AuthService{
		users:     users,
		security:  security,
		jwtSecret: []byte(jwtSecret),
		tokenTTL:  AuthTokenLifetime,
		sessions:  sessions,
		totp:      totp,
	}
}

// Login Memeriksa lock dan kredensial, mencatat hasil login, lalu menerbitkan JWT.
func (s *AuthService) Login(ctx context.Context, identifier, password, userAgent, sourceIP string) (models.User, string, *models.TOTPChallenge, error) {
	credentials, err := s.users.GetCredentialsByLogin(ctx, identifier)
	if errors.Is(err, models.ErrUserNotFound) {
		return models.User{}, "", nil, ErrInvalidCredentials
	}
	if err != nil {
		return models.User{}, "", nil, fmt.Errorf("ambil kredensial user: %w", err)
	}
	loginState, err := s.security.GetAccountLoginState(ctx, credentials.User.UserID)
	if err != nil {
		return models.User{}, "", nil, fmt.Errorf("periksa status keamanan login: %w", err)
	}
	if loginState.IsLocked && (loginState.LockExpiresAt == nil || time.Now().UTC().Before(*loginState.LockExpiresAt)) {
		return models.User{}, "", nil, ErrAccountLocked
	}

	if err := bcrypt.CompareHashAndPassword([]byte(credentials.PasswordHash), []byte(password)); err != nil {
		if credentials.User.IsActive {
			outcome, recordErr := s.security.RecordLoginFailure(ctx, credentials.User.UserID, credentials.User.Username)
			if recordErr != nil {
				return models.User{}, "", nil, fmt.Errorf("catat kegagalan login: %w", recordErr)
			}
			if outcome.State.IsLocked {
				return models.User{}, "", nil, ErrAccountLocked
			}
		}
		return models.User{}, "", nil, ErrInvalidCredentials
	}
	if !credentials.User.IsActive {
		return models.User{}, "", nil, ErrInvalidCredentials
	}
	if credentials.User.TOTPRequired {
		challenge, err := s.totp.Begin(ctx, credentials)
		return credentials.User, "", challenge, err
	}
	user, token, err := s.completeLogin(ctx, credentials, userAgent, sourceIP)
	return user, token, nil, err
}

// VerifyTOTP memvalidasi challenge dan kode sebelum menjalankan penerbitan sesi yang sama seperti login biasa.
func (s *AuthService) VerifyTOTP(ctx context.Context, input models.TOTPVerification, userAgent, sourceIP string) (models.User, string, []string, error) {
	id, err := s.totp.ChallengeUserID(ctx, input.Token)
	if err != nil {
		return models.User{}, "", nil, err
	}
	credentials, err := s.users.GetCredentialsByID(ctx, id)
	if errors.Is(err, models.ErrUserNotFound) || (err == nil && !credentials.User.IsActive) {
		return models.User{}, "", nil, ErrTOTPChallenge
	}
	if err != nil {
		return models.User{}, "", nil, err
	}
	recovery, err := s.totp.Verify(ctx, credentials, input.Token, input.Code)
	if err != nil {
		return credentials.User, "", nil, err
	}
	user, token, err := s.completeLogin(ctx, credentials, userAgent, sourceIP)
	return user, token, recovery, err
}

func (s *AuthService) completeLogin(ctx context.Context, credentials models.UserCredentials, userAgent, sourceIP string) (models.User, string, error) {
	if err := s.security.RecordSuccessfulLogin(ctx, credentials.User.UserID); err != nil {
		if errors.Is(err, models.ErrAccountLocked) {
			return models.User{}, "", ErrAccountLocked
		}
		return models.User{}, "", fmt.Errorf("reset counter kegagalan login: %w", err)
	}

	now := time.Now().UTC()
	expires := now.Add(s.tokenTTL).Truncate(time.Second)
	id, err := uuid.NewRandom()
	if err != nil {
		return models.User{}, "", fmt.Errorf("buat ID sesi: %w", err)
	}
	// ID acak pada JWT menunjuk ke sesi yang dapat dicabut di database.

	claims := jwt.MapClaims{
		"sub":      strconv.FormatInt(credentials.User.UserID, 10),
		"username": credentials.User.Username,
		"role": map[string]any{
			"role_id":          credentials.User.Role.RoleID,
			"role_name":        credentials.User.Role.RoleName,
			"role_description": credentials.User.Role.RoleDescription,
		},
		"iss": "kevinside-api",
		"iat": now.Unix(),
		"exp": expires.Unix(),
		"jti": id.String(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return models.User{}, "", fmt.Errorf("buat JWT: %w", err)
	}

	created, err := s.sessions.Create(ctx, credentials.User.UserID, credentials.PasswordHash, credentials.User.TOTPRevision, models.AuthSession{
		ID: id.String(), UserAgent: userAgent, SourceIP: sourceIP, ExpiresAt: expires,
	})
	if err != nil {
		return models.User{}, "", fmt.Errorf("simpan sesi: %w", err)
	}
	if !created {
		return models.User{}, "", ErrInvalidCredentials
	}
	return credentials.User, signedToken, nil
}

// OwnTOTPStatus hanya membaca metadata faktor akun yang sedang memakai sesi.
func (s *AuthService) OwnTOTPStatus(ctx context.Context, userID int64) (models.TOTPStatus, error) {
	return s.totp.Status(ctx, userID)
}

// ChangeOwnTOTP meminta kembali password sebelum mengubah perlindungan akun.
func (s *AuthService) ChangeOwnTOTP(ctx context.Context, userID int64, required bool, currentPassword, code string) (bool, error) {
	credentials, err := s.users.GetCredentialsByID(ctx, userID)
	if err != nil {
		return false, err
	}
	state, err := s.security.GetAccountLoginState(ctx, userID)
	if err != nil {
		return false, err
	}
	if state.IsLocked && (state.LockExpiresAt == nil || time.Now().UTC().Before(*state.LockExpiresAt)) {
		return false, ErrAccountLocked
	}

	if err := bcrypt.CompareHashAndPassword([]byte(credentials.PasswordHash), []byte(currentPassword)); err != nil {
		failure, err := s.security.RecordLoginFailure(ctx, userID, credentials.User.Username)
		if err != nil {
			return false, err
		}
		if failure.State.IsLocked {
			return false, ErrAccountLocked
		}
		return false, ErrTOTPPassword
	}
	return s.totp.SetSelfPolicy(ctx, credentials, required, code)
}
