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
}

// authSecurityRepository menetapkan operasi penyimpanan data yang dibutuhkan lapisan pemanggil.
type authSecurityRepository interface {
	GetAccountLoginState(ctx context.Context, userID int64) (models.AccountLoginState, error)
	RecordLoginFailure(ctx context.Context, userID int64, username string) (models.LoginFailureOutcome, error)
	RecordSuccessfulLogin(ctx context.Context, userID int64) error
}

type sessionCreator interface {
	Create(context.Context, int64, string, models.AuthSession) (bool, error)
}

// AuthService menjalankan use case dan aturan bisnis fitur auth.
type AuthService struct {
	users     authUserRepository
	security  authSecurityRepository
	jwtSecret []byte
	tokenTTL  time.Duration
	sessions  sessionCreator
}

// AuthTokenLifetime is shared with the browser session cookie expiration.
const AuthTokenLifetime = 24 * time.Hour

// NewAuthService membuat auth service dan menyiapkan dependency yang dibutuhkan.
func NewAuthService(users authUserRepository, security authSecurityRepository, jwtSecret string, sessions sessionCreator) *AuthService {
	return &AuthService{
		users:     users,
		security:  security,
		jwtSecret: []byte(jwtSecret),
		tokenTTL:  AuthTokenLifetime,
		sessions:  sessions,
	}
}

// Login Memeriksa lock dan kredensial, mencatat hasil login, lalu menerbitkan JWT.
func (s *AuthService) Login(ctx context.Context, identifier, password, userAgent, sourceIP string) (models.User, string, error) {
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

	created, err := s.sessions.Create(ctx, credentials.User.UserID, credentials.PasswordHash, models.AuthSession{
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
