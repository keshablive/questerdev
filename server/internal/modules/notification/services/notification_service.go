package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"quester/internal/modules/notification/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
)

// NotificationService handles notification business logic
type NotificationService struct {
	notificationRepo NotificationRepository
	templateRepo     TemplateRepository
	preferenceRepo   PreferenceRepository
	tm               database.TransactionManager
}

// NewNotificationService creates a new notification service
func NewNotificationService(
	notificationRepo NotificationRepository,
	templateRepo TemplateRepository,
	preferenceRepo PreferenceRepository,
	tm database.TransactionManager,
) *NotificationService {
	return &NotificationService{
		notificationRepo: notificationRepo,
		templateRepo:     templateRepo,
		preferenceRepo:   preferenceRepo,
		tm:               tm,
	}
}

// Create creates and stores a notification
func (s *NotificationService) Create(ctx context.Context, tenantID uuid.UUID, input *CreateNotificationInput) (*NotificationResponse, error) {
	var notification *models.Notification

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		// Check user preferences
		pref, _, err := s.preferenceRepo.FindOrCreate(ctx, tenantID, input.UserID)
		if err != nil {
			return fmt.Errorf("failed to get preferences: %w", err)
		}

		// Respect in-app preference
		if !pref.InAppEnabled && input.Channel == models.ChannelInApp {
			return nil // Skip if disabled
		}

		notification = &models.Notification{
			TenantID: tenantID,
			UserID:   input.UserID,
			Type:     input.Type,
			Channel:  input.Channel,
			Title:    input.Title,
			Body:     input.Body,
			Icon:     input.Icon,
			Data:     input.Data,
		}

		if err := s.notificationRepo.Create(ctx, notification); err != nil {
			return fmt.Errorf("failed to create notification: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	if notification == nil {
		return nil, nil // Skipped due to preference
	}

	resp := ToNotificationResponse(notification)
	return &resp, nil
}

// CreateFromTemplate creates a notification from a template with variable substitution
func (s *NotificationService) CreateFromTemplate(ctx context.Context, tenantID, userID uuid.UUID, templateName string, variables map[string]string) (*NotificationResponse, error) {
	// Find template
	template, err := s.templateRepo.FindByName(ctx, tenantID, templateName)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	// Substitute variables
	title := substituteVariables(template.Title, variables)
	body := substituteVariables(template.Body, variables)

	dataMap := map[string]interface{}{"template_id": template.ID}
	dataBytes, _ := json.Marshal(dataMap)

	input := &CreateNotificationInput{
		UserID:  userID,
		Type:    template.Type,
		Channel: template.Channel,
		Title:   title,
		Body:    body,
		Icon:    template.Icon,
		Data:    string(dataBytes),
	}

	return s.Create(ctx, tenantID, input)
}

// List returns paginated notifications for a user
func (s *NotificationService) List(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]NotificationResponse, int64, error) {
	notifications, total, err := s.notificationRepo.FindByUserID(ctx, tenantID, userID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list notifications: %w", err)
	}

	return ToNotificationResponses(notifications), total, nil
}

// GetUnreadCount returns the count of unread notifications
func (s *NotificationService) GetUnreadCount(ctx context.Context, tenantID, userID uuid.UUID) (int64, error) {
	return s.notificationRepo.GetUnreadCount(ctx, tenantID, userID)
}

// MarkRead marks a notification as read
func (s *NotificationService) MarkRead(ctx context.Context, tenantID, notificationID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		return s.notificationRepo.MarkRead(ctx, tenantID, notificationID)
	})
}

// MarkAllRead marks all notifications as read for a user
func (s *NotificationService) MarkAllRead(ctx context.Context, tenantID, userID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		return s.notificationRepo.MarkAllRead(ctx, tenantID, userID)
	})
}

// CleanupOld deletes notifications older than 90 days
func (s *NotificationService) CleanupOld(ctx context.Context, tenantID uuid.UUID) (int64, error) {
	var count int64
	err := s.tm.Do(ctx, func(ctx context.Context) error {
		var err error
		count, err = s.notificationRepo.DeleteOld(ctx, tenantID, 90*24*time.Hour)
		return err
	})
	return count, err
}

// ShouldSendToast checks if toast is enabled for a user
func (s *NotificationService) ShouldSendToast(ctx context.Context, tenantID, userID uuid.UUID) (bool, error) {
	pref, _, err := s.preferenceRepo.FindOrCreate(ctx, tenantID, userID)
	if err != nil {
		return true, nil // Default to enabled on error
	}
	return pref.ToastEnabled, nil
}

// substituteVariables replaces {{variable}} with values
func substituteVariables(template string, variables map[string]string) string {
	result := template
	for key, value := range variables {
		placeholder := "{{" + key + "}}"
		result = strings.ReplaceAll(result, placeholder, value)
	}
	return result
}
