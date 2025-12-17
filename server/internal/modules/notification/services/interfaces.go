package services

import (
	"context"
	"quester/internal/modules/notification/models"
	"time"

	"github.com/google/uuid"
)

// NotificationRepository interface
type NotificationRepository interface {
	Create(ctx context.Context, notification *models.Notification) error
	FindByID(ctx context.Context, tenantID, notificationID uuid.UUID) (*models.Notification, error)
	FindByUserID(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.Notification, int64, error)
	GetUnreadCount(ctx context.Context, tenantID, userID uuid.UUID) (int64, error)
	MarkRead(ctx context.Context, tenantID, notificationID uuid.UUID) error
	MarkAllRead(ctx context.Context, tenantID, userID uuid.UUID) error
	DeleteOld(ctx context.Context, tenantID uuid.UUID, olderThan time.Duration) (int64, error)
}

// TemplateRepository interface
type TemplateRepository interface {
	Create(ctx context.Context, template *models.Template) error
	FindByID(ctx context.Context, tenantID, templateID uuid.UUID) (*models.Template, error)
	FindByName(ctx context.Context, tenantID uuid.UUID, name string) (*models.Template, error)
	FindByType(ctx context.Context, tenantID uuid.UUID, notificationType models.NotificationType) ([]models.Template, error)
	FindAll(ctx context.Context, tenantID uuid.UUID) ([]models.Template, error)
	Update(ctx context.Context, tenantID uuid.UUID, template *models.Template) error
	Delete(ctx context.Context, tenantID, templateID uuid.UUID) error
}

// PreferenceRepository interface
type PreferenceRepository interface {
	FindOrCreate(ctx context.Context, tenantID, userID uuid.UUID) (*models.UserPreference, bool, error)
	FindByUserID(ctx context.Context, tenantID, userID uuid.UUID) (*models.UserPreference, error)
	Update(ctx context.Context, tenantID uuid.UUID, pref *models.UserPreference) error
}
