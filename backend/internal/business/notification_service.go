package business

import (
	"context"
	"errors"
	"fmt"

	"example.com/starter/backend/internal/models"
)

var ErrInvalidNotificationRequest = errors.New("permintaan notifikasi tidak valid")

type notificationRepository interface {
	List(ctx context.Context, userID int64, unreadOnly bool, limit, offset int) (models.NotificationList, error)
	MarkRead(ctx context.Context, userID, notificationID int64) error
}

type NotificationService struct{ repository notificationRepository }

func NewNotificationService(repository notificationRepository) *NotificationService {
	return &NotificationService{repository: repository}
}

func (s *NotificationService) List(ctx context.Context, userID int64, unreadOnly bool, limit, offset int) (models.NotificationList, error) {
	if userID <= 0 || limit < 1 || limit > 100 || offset < 0 {
		return models.NotificationList{}, ErrInvalidNotificationRequest
	}
	result, err := s.repository.List(ctx, userID, unreadOnly, limit, offset)
	if err != nil {
		return models.NotificationList{}, fmt.Errorf("list notifications: %w", err)
	}
	if result.Items == nil {
		result.Items = []models.Notification{}
	}
	return result, nil
}

func (s *NotificationService) MarkRead(ctx context.Context, userID, notificationID int64) error {
	if userID <= 0 || notificationID <= 0 {
		return ErrInvalidNotificationRequest
	}
	if err := s.repository.MarkRead(ctx, userID, notificationID); err != nil {
		return fmt.Errorf("mark notification read: %w", err)
	}
	return nil
}
