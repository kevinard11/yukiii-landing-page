package business

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"example.com/starter/backend/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("email/username atau password salah")
	ErrAccountLocked      = models.ErrAccountLocked
)

// authUserRepository menetapkan operasi penyimpanan data yang dibutuhkan lapisan pemanggil.
type authUserRepository interface {
	GetCredentialsByLogin(ctx context.Context, identifier string) (models.UserCredentials, error)
}

// authSecurityRepository menetapkan operasi penyimpanan data yang dibutuhkan lapisan pemanggil.
type authSecurityRepository interface {
	GetAccountLoginState(ctx context.Context, userID int64) (models.AccountLoginState, error)
	RecordLoginFailure(ctx context.Context, userID int64, username string) (models.LoginFailureOutcome, error)
	RecordSuccessfulLogin(ctx context.Context, userID int64) error
}

// AuthService menjalankan use case dan aturan bisnis fitur auth.
type AuthService struct {
	users     authUserRepository
	security  authSecurityRepository
	jwtSecret []byte
	tokenTTL  time.Duration
}

// AuthTokenLifetime is shared with the browser session cookie expiration.
const AuthTokenLifetime = 24 * time.Hour

// NewAuthService membuat auth service dan menyiapkan dependency yang dibutuhkan.
func NewAuthService(users authUserRepository, security authSecurityRepository, jwtSecret string) *AuthService {
	return &AuthService{
		users:     users,
		security:  security,
		jwtSecret: []byte(jwtSecret),
		tokenTTL:  AuthTokenLifetime,
	}
}

// Login Memeriksa lock dan kredensial, mencatat hasil login, lalu menerbitkan JWT.
func (s *AuthService) Login(ctx context.Context, identifier, password string) (models.User, string, error) {
	credentials, err := s.users.GetCredentialsByLogin(ctx, identifier)
	if errors.Is(err, models.ErrUserNotFound) {
		return models.User{}, "", ErrInvalidCredentials
	}
	if err != nil {
		return models.User{}, "", fmt.Errorf("ambil kredensial user: %w", err)
	}
	loginState, err := s.security.GetAccountLoginState(ctx, credentials.User.UserID)
	if err != nil {
		return models.User{}, "", fmt.Errorf("periksa status keamanan login: %w", err)
	}
	if loginState.IsLocked && (loginState.LockExpiresAt == nil || time.Now().UTC().Before(*loginState.LockExpiresAt)) {
		return models.User{}, "", ErrAccountLocked
	}

	if err := bcrypt.CompareHashAndPassword([]byte(credentials.PasswordHash), []byte(password)); err != nil {
		if credentials.User.IsActive {
			outcome, recordErr := s.security.RecordLoginFailure(ctx, credentials.User.UserID, credentials.User.Username)
			if recordErr != nil {
				return models.User{}, "", fmt.Errorf("catat kegagalan login: %w", recordErr)
			}
			if outcome.State.IsLocked {
				return models.User{}, "", ErrAccountLocked
			}
		}
		return models.User{}, "", ErrInvalidCredentials
	}
	if !credentials.User.IsActive {
		return models.User{}, "", ErrInvalidCredentials
	}
	if err := s.security.RecordSuccessfulLogin(ctx, credentials.User.UserID); err != nil {
		if errors.Is(err, models.ErrAccountLocked) {
			return models.User{}, "", ErrAccountLocked
		}
		return models.User{}, "", fmt.Errorf("reset counter kegagalan login: %w", err)
	}

	now := time.Now()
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
		"exp": now.Add(s.tokenTTL).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return models.User{}, "", fmt.Errorf("buat JWT: %w", err)
	}

	return credentials.User, signedToken, nil
}
