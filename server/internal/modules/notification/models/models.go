package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Domain errors
var (
	ErrNotificationNotFound = errors.New("notification not found")
	ErrTemplateNotFound     = errors.New("template not found")
	ErrPreferenceNotFound   = errors.New("preference not found")
)

// NotificationChannel represents the notification channel
type NotificationChannel string

const (
	ChannelPush  NotificationChannel = "push"
	ChannelEmail NotificationChannel = "email"
	ChannelInApp NotificationChannel = "in_app"
	ChannelSMS   NotificationChannel = "sms"
)

// NotificationType represents the type of notification
type NotificationType string

const (
	NotificationTypeXPGained         NotificationType = "xp_gained"
	NotificationTypeLevelUp          NotificationType = "level_up"
	NotificationTypeBadgeUnlocked    NotificationType = "badge_unlocked"
	NotificationTypeQuestEnrolled    NotificationType = "quest_enrolled"
	NotificationTypeQuestComplete    NotificationType = "quest_complete"
	NotificationTypeCourseCompleted  NotificationType = "course_completed"
	NotificationTypeLessonCompleted  NotificationType = "lesson_completed"
	NotificationTypeAssessmentPassed NotificationType = "assessment_passed"
	NotificationTypeStreamScheduled  NotificationType = "stream_scheduled"
	NotificationTypeOrderCompleted   NotificationType = "order_completed"
	NotificationTypeNewMessage       NotificationType = "new_message"
	NotificationTypeGeneral          NotificationType = "general"
)

// Notification represents a notification
type Notification struct {
	ID        uuid.UUID           `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID           `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID    uuid.UUID           `gorm:"type:uuid;not null;index:idx_notification_user_tenant" json:"user_id"`
	Channel   NotificationChannel `gorm:"type:varchar(20);not null" json:"channel"`
	Type      NotificationType    `gorm:"type:varchar(50);default:'general'" json:"type"`
	Title     string              `gorm:"type:varchar(255);not null" json:"title"`
	Body      string              `gorm:"type:text" json:"body"`
	Icon      string              `gorm:"type:varchar(50)" json:"icon,omitempty"` // Emoji or icon name
	Data      string              `gorm:"type:jsonb" json:"data,omitempty"`       // Custom payload
	IsRead    bool                `gorm:"default:false;index:idx_notification_user_tenant" json:"is_read"`
	ReadAt    *time.Time          `json:"read_at,omitempty"`
	SentAt    *time.Time          `json:"sent_at,omitempty"`
	CreatedAt time.Time           `gorm:"autoCreateTime" json:"created_at"`
}

// Template represents a notification template
type Template struct {
	ID        uuid.UUID           `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID           `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Name      string              `gorm:"type:varchar(100);not null;uniqueIndex:idx_template_name_tenant" json:"name"`
	Type      NotificationType    `gorm:"type:varchar(50)" json:"type"`
	Channel   NotificationChannel `gorm:"type:varchar(20);not null" json:"channel"`
	Subject   string              `gorm:"type:varchar(255)" json:"subject,omitempty"` // For email
	Title     string              `gorm:"type:varchar(255)" json:"title"`
	Body      string              `gorm:"type:text;not null" json:"body"`
	Icon      string              `gorm:"type:varchar(50)" json:"icon,omitempty"`
	Variables string              `gorm:"type:jsonb" json:"variables"` // Expected variables
	IsActive  bool                `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time           `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time           `gorm:"autoUpdateTime" json:"updated_at"`
}

// UserPreference represents user notification preferences
type UserPreference struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_pref_user_tenant" json:"user_id"`
	InAppEnabled bool      `gorm:"default:true" json:"in_app_enabled"`
	PushEnabled  bool      `gorm:"default:true" json:"push_enabled"`
	EmailEnabled bool      `gorm:"default:true" json:"email_enabled"`
	SMSEnabled   bool      `gorm:"default:false" json:"sms_enabled"`
	ToastEnabled bool      `gorm:"default:true" json:"toast_enabled"`
	Preferences  string    `gorm:"type:jsonb" json:"preferences"` // Granular per-type settings
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName sets custom table names
func (Notification) TableName() string   { return "notifications" }
func (Template) TableName() string       { return "notification_templates" }
func (UserPreference) TableName() string { return "notification_preferences" }
