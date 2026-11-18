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

var ErrInvalidCredentials = errors.New("email/username atau password salah")

type authUserRepository interface {
	GetCredentialsByLogin(ctx context.Context, identifier string) (models.UserCredentials, error)
}

type AuthService struct {
	users     authUserRepository
	jwtSecret []byte
	tokenTTL  time.Duration
}

func NewAuthService(users authUserRepository, jwtSecret string) *AuthService {
	return &AuthService{
		users:     users,
		jwtSecret: []byte(jwtSecret),
		tokenTTL:  24 * time.Hour,
	}
}

func (s *AuthService) Login(ctx context.Context, identifier, password string) (models.User, string, error) {
	credentials, err := s.users.GetCredentialsByLogin(ctx, identifier)
	if errors.Is(err, models.ErrUserNotFound) {
		return models.User{}, "", ErrInvalidCredentials
	}
	if err != nil {
		return models.User{}, "", fmt.Errorf("ambil kredensial user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(credentials.PasswordHash), []byte(password)); err != nil || !credentials.User.IsActive {
		return models.User{}, "", ErrInvalidCredentials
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
