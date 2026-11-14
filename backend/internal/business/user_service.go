package business

import (
	"context"

	"example.com/starter/backend/internal/models"
)

type userRepository interface {
	GetAllUser(ctx context.Context) ([]models.User, error)
}

type UserService struct {
	users userRepository
}

func NewUserService(users userRepository) *UserService {
	return &UserService{users: users}
}

func (s *UserService) GetAllUser(ctx context.Context) ([]models.User, error) {
	return s.users.GetAllUser(ctx)
}
