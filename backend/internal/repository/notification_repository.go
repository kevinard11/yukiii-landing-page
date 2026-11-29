package repository

import (
	"context"
	"fmt"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NotificationRepository membaca dan mengubah data notifikasi di PostgreSQL.
type NotificationRepository struct{ db *pgxpool.Pool }

// NewNotificationRepository membuat notification repository dan menyiapkan dependency yang dibutuhkan.
func NewNotificationRepository(db *pgxpool.Pool) *NotificationRepository {
	return &NotificationRepository{db: db}
}

// List menjalankan list di PostgreSQL.
func (r *NotificationRepository) List(ctx context.Context, userID int64, unreadOnly bool, limit, offset int) (models.NotificationList, error) {
	var total int64
	if err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM public.notifications n
		WHERE n.recipient_user_id = $1 AND n.is_deleted=FALSE
		  AND EXISTS (SELECT 1 FROM public."user" u WHERE u.user_id=n.recipient_user_id AND u.is_deleted=FALSE)
		  AND (NOT $2 OR n.read_at IS NULL)
	`, userID, unreadOnly).Scan(&total); err != nil {
		return models.NotificationList{}, fmt.Errorf("count notifications: %w", err)
	}
	rows, err := r.db.Query(ctx, `
		SELECT notification_id, recipient_user_id, actor_user_id, related_user_id,
		       event_type, title, message, entity_type, entity_id, created_at, updated_at, read_at
		FROM public.notifications n
		WHERE n.recipient_user_id = $1 AND n.is_deleted=FALSE
		  AND EXISTS (SELECT 1 FROM public."user" u WHERE u.user_id=n.recipient_user_id AND u.is_deleted=FALSE)
		  AND (NOT $2 OR n.read_at IS NULL)
		ORDER BY n.created_at DESC, n.notification_id DESC
		LIMIT $3 OFFSET $4
	`, userID, unreadOnly, limit, offset)
	if err != nil {
		return models.NotificationList{}, fmt.Errorf("query notifications: %w", err)
	}
	// Tutup hasil query agar cursor dan koneksi database dapat digunakan kembali.
	defer rows.Close()
	items := make([]models.Notification, 0)
	for rows.Next() {
		var item models.Notification
		if err := rows.Scan(&item.NotificationID, &item.RecipientUserID, &item.ActorUserID, &item.RelatedUserID,
			&item.EventType, &item.Title, &item.Message, &item.EntityType, &item.EntityID,
			&item.CreatedAt, &item.UpdatedAt, &item.ReadAt); err != nil {
			return models.NotificationList{}, fmt.Errorf("scan notification: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return models.NotificationList{}, fmt.Errorf("iterate notifications: %w", err)
	}
	return models.NotificationList{Items: items, Total: total, Limit: limit, Offset: offset}, nil
}

// MarkRead menjalankan mark read di PostgreSQL.
func (r *NotificationRepository) MarkRead(ctx context.Context, userID, notificationID int64) error {
	result, err := r.db.Exec(ctx, `
		UPDATE public.notifications
		SET read_at = COALESCE(read_at, CURRENT_TIMESTAMP)
		WHERE recipient_user_id = $1 AND notification_id = $2 AND is_deleted=FALSE
	`, userID, notificationID)
	if err != nil {
		return fmt.Errorf("mark notification as read: %w", err)
	}
	if result.RowsAffected() == 0 {
		return models.ErrNotificationNotFound
	}
	return nil
}
