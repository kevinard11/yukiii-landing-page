package business

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strconv"
	"strings"
	"unicode/utf8"

	"example.com/starter/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidUserInput = errors.New("data user tidak valid")

// CreateUserInput menampung data input untuk operasi create user input.
type CreateUserInput struct {
	Username string
	Email    string
	Password string
	Profile  models.Profile
}

// UpdateUserInput menampung data input untuk operasi update user input.
type UpdateUserInput struct {
	Username        *string
	Email           *string
	Password        *string
	CurrentPassword string
	AdminOverride   bool
	Profile         *models.ProfilePatch
}

// userRepository menetapkan operasi penyimpanan data yang dibutuhkan lapisan pemanggil.
type userRepository interface {
	GetAllUser(ctx context.Context) ([]models.User, error)
	GetUserByID(ctx context.Context, userID int64) (models.User, error)
	GetUserByUsername(ctx context.Context, username string) (models.User, error)
	GetCredentialsByID(ctx context.Context, userID int64) (models.UserCredentials, error)
	CreateUser(ctx context.Context, username, email, passwordHash, roleName string, profile models.Profile) (models.User, error)
	UpdateUser(ctx context.Context, userID int64, username, email, passwordHash *string, profile *models.ProfilePatch) (models.User, error)
}

// UserService menjalankan use case dan aturan bisnis fitur user.
type UserService struct {
	users userRepository
}

// NewUserService membuat user service dan menyiapkan dependency yang dibutuhkan.
func NewUserService(users userRepository) *UserService {
	return &UserService{users: users}
}

// GetAllUser Mengambil daftar user beserta data profil dan role.
func (s *UserService) GetAllUser(ctx context.Context) ([]models.User, error) {
	return s.users.GetAllUser(ctx)
}

// GetUserByIdentifier Mengambil user berdasarkan username atau email.
func (s *UserService) GetUserByIdentifier(ctx context.Context, identifier string) (models.User, error) {
	if userID, err := strconv.ParseInt(identifier, 10, 64); err == nil {
		if userID <= 0 {
			return models.User{}, models.ErrUserNotFound
		}
		return s.users.GetUserByID(ctx, userID)
	}
	return s.users.GetUserByUsername(ctx, identifier)
}

// CreateUser membuat user sesuai aturan bisnis aplikasi.
func (s *UserService) CreateUser(ctx context.Context, input CreateUserInput, role string) (models.User, error) {
	input.Username = strings.TrimSpace(input.Username)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.Profile.Hobbies = strings.TrimSpace(input.Profile.Hobbies)
	input.Profile.Phone = strings.TrimSpace(input.Profile.Phone)
	input.Profile.Job = strings.TrimSpace(input.Profile.Job)
	if input.Username == "" || len(input.Username) > 100 || !validEmail(input.Email) {
		return models.User{}, ErrInvalidUserInput
	}
	if err := ValidatePassword(input.Password); err != nil {
		return models.User{}, err
	}
	if role != "admin" && role != "user" {
		return models.User{}, ErrInvalidUserInput
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, fmt.Errorf("hash password: %w", err)
	}
	return s.users.CreateUser(ctx, input.Username, input.Email, string(passwordHash), role, input.Profile)
}

// UpdateUser memperbarui user sesuai aturan bisnis aplikasi.
func (s *UserService) UpdateUser(ctx context.Context, userID int64, input UpdateUserInput) (models.User, error) {
	var username, email, passwordHash *string
	if input.Username != nil {
		value := strings.TrimSpace(*input.Username)
		if value == "" || len(value) > 100 {
			return models.User{}, ErrInvalidUserInput
		}
		username = &value
	}
	if input.Email != nil {
		value := strings.ToLower(strings.TrimSpace(*input.Email))
		if !validEmail(value) {
			return models.User{}, ErrInvalidUserInput
		}
		email = &value
	}
	if input.Password != nil {
		if err := ValidatePassword(*input.Password); err != nil {
			return models.User{}, err
		}
		if !input.AdminOverride {
			if input.CurrentPassword == "" {
				return models.User{}, ErrInvalidUserInput
			}
			credentials, err := s.users.GetCredentialsByID(ctx, userID)
			if err != nil {
				return models.User{}, err
			}
			if err := bcrypt.CompareHashAndPassword([]byte(credentials.PasswordHash), []byte(input.CurrentPassword)); err != nil {
				return models.User{}, ErrInvalidCredentials
			}
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(*input.Password), bcrypt.DefaultCost)
		if err != nil {
			return models.User{}, fmt.Errorf("hash password: %w", err)
		}
		hashed := string(hash)
		passwordHash = &hashed
	}
	profile := input.Profile
	if profile != nil {
		for _, field := range []struct {
			value **string
			limit int
		}{{&profile.Hobbies, 300}, {&profile.Phone, 40}, {&profile.Job, 160}} {
			if *field.value == nil {
				continue
			}
			value := strings.TrimSpace(**field.value)
			if utf8.RuneCountInString(value) > field.limit {
				return models.User{}, ErrInvalidUserInput
			}
			*field.value = &value
		}
		if profile.Hobbies == nil && profile.Phone == nil && profile.Job == nil {
			profile = nil
		}
	}
	if username == nil && email == nil && passwordHash == nil && profile == nil {
		return models.User{}, ErrInvalidUserInput
	}
	return s.users.UpdateUser(ctx, userID, username, email, passwordHash, profile)
}

// validEmail Memeriksa format dasar alamat email.
func validEmail(value string) bool {
	parsed, err := mail.ParseAddress(value)
	return err == nil && parsed.Address == value && strings.Contains(value, ".")
}
