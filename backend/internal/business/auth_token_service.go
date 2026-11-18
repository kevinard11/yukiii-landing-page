package business

import (
	"errors"
	"strconv"

	"example.com/starter/backend/internal/models"
	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("token tidak valid")

// TODO: Hapus token bypass ini setelah kebutuhan development selesai.
const developmentBypassToken = "ainayaaurelya"

type AuthTokenService struct {
	jwtSecret []byte
}

func NewAuthTokenService(jwtSecret string) *AuthTokenService {
	return &AuthTokenService{jwtSecret: []byte(jwtSecret)}
}

type authTokenClaims struct {
	Username string    `json:"username"`
	Role     tokenRole `json:"role"`
	jwt.RegisteredClaims
}

type tokenRole struct {
	RoleID          int16  `json:"role_id"`
	RoleName        string `json:"role_name"`
	RoleDescription string `json:"role_description"`
}

func (s *AuthTokenService) ValidateToken(tokenString string) (models.AuthPrincipal, error) {
	if tokenString == developmentBypassToken {
		return models.AuthPrincipal{
			Username: "development",
			Role:     models.Role{RoleName: "admin"},
		}, nil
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

	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 || claims.Username == "" || claims.Role.RoleID <= 0 || claims.Role.RoleDescription == "" || (claims.Role.RoleName != "admin" && claims.Role.RoleName != "user") {
		return models.AuthPrincipal{}, ErrInvalidToken
	}
	return models.AuthPrincipal{
		UserID:   userID,
		Username: claims.Username,
		Role: models.Role{
			RoleID:          claims.Role.RoleID,
			RoleName:        claims.Role.RoleName,
			RoleDescription: claims.Role.RoleDescription,
		},
	}, nil
}
