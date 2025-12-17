package repositories

import (
	"context"
	"time"

	"quester/internal/modules/notification/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// NotificationRepository handles notification data access
type NotificationRepository struct {
	db *gorm.DB
}

// NewNotificationRepository creates a new notification repository
func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

// Create creates a new notification
func (r *NotificationRepository) Create(ctx context.Context, notification *models.Notification) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(notification).Error
}

// FindByID finds a notification by ID
func (r *NotificationRepository) FindByID(ctx context.Context, tenantID, notificationID uuid.UUID) (*models.Notification, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var notification models.Notification
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, notificationID).
		First(&notification).Error
	if err != nil {
		return nil, err
	}
	return &notification, nil
}

// FindByUserID returns paginated notifications for a user
func (r *NotificationRepository) FindByUserID(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.Notification, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var notifications []models.Notification
	var total int64

	// Count total
	if err := db.WithContext(ctx).
		Model(&models.Notification{}).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	offset := (page - 1) * pageSize
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&notifications).Error
	if err != nil {
		return nil, 0, err
	}

	return notifications, total, nil
}

// GetUnreadCount returns the count of unread notifications for a user
func (r *NotificationRepository) GetUnreadCount(ctx context.Context, tenantID, userID uuid.UUID) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).
		Model(&models.Notification{}).
		Where("tenant_id = ? AND user_id = ? AND is_read = ?", tenantID, userID, false).
		Count(&count).Error
	return count, err
}

// MarkRead marks a notification as read
func (r *NotificationRepository) MarkRead(ctx context.Context, tenantID, notificationID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	now := time.Now()
	return db.WithContext(ctx).
		Model(&models.Notification{}).
		Where("tenant_id = ? AND id = ?", tenantID, notificationID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": now,
		}).Error
}

// MarkAllRead marks all notifications as read for a user
func (r *NotificationRepository) MarkAllRead(ctx context.Context, tenantID, userID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	now := time.Now()
	return db.WithContext(ctx).
		Model(&models.Notification{}).
		Where("tenant_id = ? AND user_id = ? AND is_read = ?", tenantID, userID, false).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": now,
		}).Error
}

// DeleteOld deletes notifications older than the specified duration
func (r *NotificationRepository) DeleteOld(ctx context.Context, tenantID uuid.UUID, olderThan time.Duration) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	cutoff := time.Now().Add(-olderThan)
	result := db.WithContext(ctx).
		Where("tenant_id = ? AND created_at < ?", tenantID, cutoff).
		Delete(&models.Notification{})
	return result.RowsAffected, result.Error
}
