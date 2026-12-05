package business

import (
	"errors"
	"strconv"

	"example.com/starter/backend/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var ErrInvalidToken = errors.New("token tidak valid")

// Development tokens are disabled by default in production. Set
// DEV_TOKENS_ENABLED=false there to ensure they cannot authenticate.
const (
	DevelopmentAdminToken  = "ainayaaurelya"
	DevelopmentAinayaToken = "ainayaaurel"
)

// AuthTokenService menjalankan use case dan aturan bisnis fitur auth token.
type AuthTokenService struct {
	jwtSecret                []byte
	developmentTokensEnabled bool
	developmentPrincipals    map[string]models.AuthPrincipal
}

// NewAuthTokenService membuat auth token service dan menyiapkan dependency yang dibutuhkan.
func NewAuthTokenService(jwtSecret string, developmentTokensEnabled bool, developmentPrincipals map[string]models.AuthPrincipal) *AuthTokenService {
	return &AuthTokenService{
		jwtSecret:                []byte(jwtSecret),
		developmentTokensEnabled: developmentTokensEnabled,
		developmentPrincipals:    developmentPrincipals,
	}
}

// authTokenClaims menyimpan state yang dibutuhkan fitur auth token claims.
type authTokenClaims struct {
	Username string    `json:"username"`
	Role     tokenRole `json:"role"`
	jwt.RegisteredClaims
}

// tokenRole menyimpan state yang dibutuhkan fitur token role.
type tokenRole struct {
	RoleID          int16  `json:"role_id"`
	RoleName        string `json:"role_name"`
	RoleDescription string `json:"role_description"`
}

// ValidateToken Memvalidasi JWT atau token development lalu menghasilkan principal user.
func (s *AuthTokenService) ValidateToken(tokenString string) (models.AuthPrincipal, error) {
	if principal, ok := s.developmentPrincipals[tokenString]; ok && s.developmentTokensEnabled {
		if principal.UserID <= 0 || principal.Username == "" || (principal.Role.RoleName != "admin" && principal.Role.RoleName != "user") {
			return models.AuthPrincipal{}, ErrInvalidToken
		}
		return principal, nil
	}

	claims := &authTokenClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, ErrInvalidToken
			}
			return s.jwtSecret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer("kevinside-api"),
	)
	if err != nil || token == nil || !token.Valid || claims.Subject == "" || claims.ExpiresAt == nil {
		return models.AuthPrincipal{}, ErrInvalidToken
	}

	// JWT sebelum migrasi tidak memiliki ID sesi dan perlu login ulang.
	id, idErr := uuid.Parse(claims.ID)
	if idErr != nil || id.Version() != 4 || id.String() != claims.ID {
		return models.AuthPrincipal{}, ErrInvalidToken
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 || claims.Username == "" || claims.Role.RoleID <= 0 || claims.Role.RoleDescription == "" || claims.Role.RoleName == "" {
		return models.AuthPrincipal{}, ErrInvalidToken
	}
	return models.AuthPrincipal{
		UserID:    userID,
		SessionID: claims.ID,
		Username:  claims.Username,
		Role: models.Role{
			RoleID:          claims.Role.RoleID,
			RoleName:        claims.Role.RoleName,
			RoleDescription: claims.Role.RoleDescription,
		},
	}, nil
}
