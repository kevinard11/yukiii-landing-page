package business

import (
	"context"
	"errors"
	"fmt"

	"example.com/starter/backend/internal/models"
)

var ErrInvalidLoginSecurityPolicy = errors.New("kebijakan keamanan login tidak valid")

type UpdateLoginSecurityPolicyInput struct {
	MaxFailedAttempts    *int
	FailureWindowMinutes *int
	LockDurationMinutes  *int
}

type LoginSecurityRepository interface {
	GetLoginSecurityPolicy(ctx context.Context) (models.LoginSecurityPolicy, error)
	UpdateLoginSecurityPolicy(ctx context.Context, policy models.LoginSecurityPolicy) (models.LoginSecurityPolicy, error)
	ListLockedAccounts(ctx context.Context) ([]models.LockedAccount, error)
	UnlockAccount(ctx context.Context, userID, adminID int64, adminUsername string) error
}

type LoginSecurityService struct {
	repository LoginSecurityRepository
}

func NewLoginSecurityService(repository LoginSecurityRepository) *LoginSecurityService {
	return &LoginSecurityService{repository: repository}
}

func (s *LoginSecurityService) GetPolicy(ctx context.Context) (models.LoginSecurityPolicy, error) {
	return s.repository.GetLoginSecurityPolicy(ctx)
}

func (s *LoginSecurityService) UpdatePolicy(ctx context.Context, input UpdateLoginSecurityPolicyInput) (models.LoginSecurityPolicy, error) {
	if input.MaxFailedAttempts == nil && input.FailureWindowMinutes == nil && input.LockDurationMinutes == nil {
		return models.LoginSecurityPolicy{}, ErrInvalidLoginSecurityPolicy
	}
	policy, err := s.repository.GetLoginSecurityPolicy(ctx)
	if err != nil {
		return models.LoginSecurityPolicy{}, fmt.Errorf("ambil kebijakan keamanan login: %w", err)
	}
	if input.MaxFailedAttempts != nil {
		policy.MaxFailedAttempts = *input.MaxFailedAttempts
	}
	if input.FailureWindowMinutes != nil {
		policy.FailureWindowMinutes = *input.FailureWindowMinutes
	}
	if input.LockDurationMinutes != nil {
		policy.LockDurationMinutes = *input.LockDurationMinutes
	}
	if policy.MaxFailedAttempts < 1 || policy.MaxFailedAttempts > 20 ||
		policy.FailureWindowMinutes < 1 || policy.FailureWindowMinutes > 1440 ||
		policy.LockDurationMinutes < 1 || policy.LockDurationMinutes > 10080 {
		return models.LoginSecurityPolicy{}, ErrInvalidLoginSecurityPolicy
	}
	updated, err := s.repository.UpdateLoginSecurityPolicy(ctx, policy)
	if err != nil {
		return models.LoginSecurityPolicy{}, fmt.Errorf("perbarui kebijakan keamanan login: %w", err)
	}
	return updated, nil
}

func (s *LoginSecurityService) ListLockedAccounts(ctx context.Context) ([]models.LockedAccount, error) {
	accounts, err := s.repository.ListLockedAccounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("daftar akun terkunci: %w", err)
	}
	if accounts == nil {
		accounts = []models.LockedAccount{}
	}
	return accounts, nil
}

func (s *LoginSecurityService) UnlockAccount(ctx context.Context, userID int64, admin models.AuthPrincipal) error {
	if userID <= 0 || admin.UserID <= 0 || admin.Role.RoleName != "admin" {
		return ErrInvalidLoginSecurityPolicy
	}
	if err := s.repository.UnlockAccount(ctx, userID, admin.UserID, admin.Username); err != nil {
		return fmt.Errorf("buka kunci akun %d: %w", userID, err)
	}
	return nil
}
