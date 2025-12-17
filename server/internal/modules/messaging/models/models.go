package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Domain errors
var (
	ErrConversationNotFound = errors.New("conversation not found")
	ErrMessageNotFound      = errors.New("message not found")
	ErrNotParticipant       = errors.New("user is not a participant")
	ErrCannotDMSelf         = errors.New("cannot create DM with yourself")
	ErrConversationExists   = errors.New("direct conversation already exists")
)

// ConversationType represents the type of conversation
type ConversationType string

const (
	ConversationTypeDirect ConversationType = "direct"
	ConversationTypeGroup  ConversationType = "group"
)

// MessageType represents the type of message
type MessageType string

const (
	MessageTypeText  MessageType = "text"
	MessageTypeImage MessageType = "image"
	MessageTypeFile  MessageType = "file"
)

// Conversation represents a chat conversation
type Conversation struct {
	ID            uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID        `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Type          ConversationType `gorm:"type:varchar(20);default:'direct'" json:"type"`
	Name          string           `gorm:"type:varchar(255)" json:"name,omitempty"` // For group chats
	ImageURL      string           `gorm:"type:varchar(500)" json:"image_url,omitempty"`
	CreatorID     uuid.UUID        `gorm:"type:uuid" json:"creator_id,omitempty"`
	LastMessageAt *time.Time       `json:"last_message_at,omitempty"`
	CreatedAt     time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time        `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt     gorm.DeletedAt   `gorm:"index" json:"-"`

	// Relationships
	Participants []Participant `gorm:"foreignKey:ConversationID" json:"participants,omitempty"`
	Messages     []Message     `gorm:"foreignKey:ConversationID" json:"messages,omitempty"`
}

// Participant represents a user in a conversation
type Participant struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"tenant_id"`
	ConversationID uuid.UUID  `gorm:"type:uuid;not null;index:idx_participant_conv_user,unique" json:"conversation_id"`
	UserID         uuid.UUID  `gorm:"type:uuid;not null;index:idx_participant_conv_user,unique" json:"user_id"`
	IsAdmin        bool       `gorm:"default:false" json:"is_admin"` // For group management
	LastReadAt     *time.Time `json:"last_read_at,omitempty"`
	JoinedAt       time.Time  `gorm:"autoCreateTime" json:"joined_at"`
}

// Message represents a chat message
type Message struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	ConversationID uuid.UUID      `gorm:"type:uuid;not null;index" json:"conversation_id"`
	SenderID       uuid.UUID      `gorm:"type:uuid;not null;index" json:"sender_id"`
	Content        string         `gorm:"type:text" json:"content"`
	MessageType    MessageType    `gorm:"type:varchar(20);default:'text'" json:"message_type"`
	AttachmentURL  string         `gorm:"type:varchar(500)" json:"attachment_url,omitempty"`
	IsEdited       bool           `gorm:"default:false" json:"is_edited"`
	CreatedAt      time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName sets custom table names
func (Conversation) TableName() string { return "conversations" }
func (Participant) TableName() string  { return "participants" }
func (Message) TableName() string      { return "messages" }
