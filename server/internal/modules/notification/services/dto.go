package services

import (
	"time"

	"quester/internal/modules/notification/models"

	"github.com/google/uuid"
)

// ========================================
// Notification DTOs
// ========================================

// NotificationResponse represents a notification in responses
type NotificationResponse struct {
	ID        uuid.UUID `json:"id"`
	Type      string    `json:"type"`
	Channel   string    `json:"channel"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Icon      string    `json:"icon,omitempty"`
	Data      string    `json:"data,omitempty"`
	IsRead    bool      `json:"is_read"`
	ReadAt    *string   `json:"read_at,omitempty"`
	CreatedAt string    `json:"created_at"`
}

// CreateNotificationInput represents input for creating a notification
type CreateNotificationInput struct {
	UserID  uuid.UUID                  `json:"user_id" validate:"required"`
	Type    models.NotificationType    `json:"type"`
	Channel models.NotificationChannel `json:"channel"`
	Title   string                     `json:"title" validate:"required"`
	Body    string                     `json:"body"`
	Icon    string                     `json:"icon"`
	Data    string                     `json:"data"`
}

// UnreadCountResponse represents unread count response
type UnreadCountResponse struct {
	Count int64 `json:"count"`
}

// ========================================
// Template DTOs
// ========================================

// TemplateResponse represents a template in responses
type TemplateResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Channel   string    `json:"channel"`
	Subject   string    `json:"subject,omitempty"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Icon      string    `json:"icon,omitempty"`
	Variables string    `json:"variables,omitempty"`
	IsActive  bool      `json:"is_active"`
}

// CreateTemplateInput represents input for creating a template
type CreateTemplateInput struct {
	Name      string `json:"name" validate:"required,min=1,max=100"`
	Type      string `json:"type" validate:"required"`
	Channel   string `json:"channel" validate:"required,oneof=in_app push email sms"`
	Subject   string `json:"subject,omitempty"`
	Title     string `json:"title" validate:"required"`
	Body      string `json:"body" validate:"required"`
	Icon      string `json:"icon,omitempty"`
	Variables string `json:"variables,omitempty"`
}

// UpdateTemplateInput represents input for updating a template
type UpdateTemplateInput struct {
	Name      *string `json:"name,omitempty"`
	Type      *string `json:"type,omitempty"`
	Channel   *string `json:"channel,omitempty"`
	Subject   *string `json:"subject,omitempty"`
	Title     *string `json:"title,omitempty"`
	Body      *string `json:"body,omitempty"`
	Icon      *string `json:"icon,omitempty"`
	Variables *string `json:"variables,omitempty"`
	IsActive  *bool   `json:"is_active,omitempty"`
}

// ========================================
// Preference DTOs
// ========================================

// PreferenceResponse represents user preferences in responses
type PreferenceResponse struct {
	InAppEnabled bool   `json:"in_app_enabled"`
	PushEnabled  bool   `json:"push_enabled"`
	EmailEnabled bool   `json:"email_enabled"`
	SMSEnabled   bool   `json:"sms_enabled"`
	ToastEnabled bool   `json:"toast_enabled"`
	Preferences  string `json:"preferences,omitempty"`
}

// UpdatePreferenceInput represents input for updating preferences
type UpdatePreferenceInput struct {
	InAppEnabled *bool   `json:"in_app_enabled,omitempty"`
	PushEnabled  *bool   `json:"push_enabled,omitempty"`
	EmailEnabled *bool   `json:"email_enabled,omitempty"`
	SMSEnabled   *bool   `json:"sms_enabled,omitempty"`
	ToastEnabled *bool   `json:"toast_enabled,omitempty"`
	Preferences  *string `json:"preferences,omitempty"`
}

// ========================================
// Toast DTOs
// ========================================

// ToastMessage represents a real-time toast message
type ToastMessage struct {
	ID    string                 `json:"id"`
	Type  string                 `json:"type"`
	Title string                 `json:"title"`
	Body  string                 `json:"body"`
	Icon  string                 `json:"icon,omitempty"`
	Data  map[string]interface{} `json:"data,omitempty"`
}

// ========================================
// Conversion Helpers
// ========================================

// ToNotificationResponse converts model to response
func ToNotificationResponse(n *models.Notification) NotificationResponse {
	resp := NotificationResponse{
		ID:        n.ID,
		Type:      string(n.Type),
		Channel:   string(n.Channel),
		Title:     n.Title,
		Body:      n.Body,
		Icon:      n.Icon,
		Data:      n.Data,
		IsRead:    n.IsRead,
		CreatedAt: n.CreatedAt.Format(time.RFC3339),
	}
	if n.ReadAt != nil {
		readAt := n.ReadAt.Format(time.RFC3339)
		resp.ReadAt = &readAt
	}
	return resp
}

// ToNotificationResponses converts a slice of models to responses
func ToNotificationResponses(notifications []models.Notification) []NotificationResponse {
	responses := make([]NotificationResponse, len(notifications))
	for i, n := range notifications {
		responses[i] = ToNotificationResponse(&n)
	}
	return responses
}

// ToTemplateResponse converts model to response
func ToTemplateResponse(t *models.Template) TemplateResponse {
	return TemplateResponse{
		ID:        t.ID,
		Name:      t.Name,
		Type:      string(t.Type),
		Channel:   string(t.Channel),
		Subject:   t.Subject,
		Title:     t.Title,
		Body:      t.Body,
		Icon:      t.Icon,
		Variables: t.Variables,
		IsActive:  t.IsActive,
	}
}

// ToTemplateResponses converts a slice of models to responses
func ToTemplateResponses(templates []models.Template) []TemplateResponse {
	responses := make([]TemplateResponse, len(templates))
	for i, t := range templates {
		responses[i] = ToTemplateResponse(&t)
	}
	return responses
}

// ToPreferenceResponse converts model to response
func ToPreferenceResponse(p *models.UserPreference) PreferenceResponse {
	return PreferenceResponse{
		InAppEnabled: p.InAppEnabled,
		PushEnabled:  p.PushEnabled,
		EmailEnabled: p.EmailEnabled,
		SMSEnabled:   p.SMSEnabled,
		ToastEnabled: p.ToastEnabled,
		Preferences:  p.Preferences,
	}
}
