package services

import (
	"time"

	"github.com/google/uuid"
)

// ========================================
// Conversation DTOs
// ========================================

// CreateDirectConversationInput creates a DM
type CreateDirectConversationInput struct {
	UserID uuid.UUID `json:"user_id" validate:"required"`
}

// CreateGroupConversationInput creates a group chat
type CreateGroupConversationInput struct {
	Name           string      `json:"name" validate:"required,min=1,max=100"`
	ImageURL       string      `json:"image_url,omitempty"`
	ParticipantIDs []uuid.UUID `json:"participant_ids" validate:"required,min=1"`
}

// ConversationResponse is the conversation response
type ConversationResponse struct {
	ID            uuid.UUID             `json:"id"`
	Type          string                `json:"type"`
	Name          string                `json:"name,omitempty"`
	ImageURL      string                `json:"image_url,omitempty"`
	Participants  []ParticipantResponse `json:"participants"`
	LastMessage   *MessageResponse      `json:"last_message,omitempty"`
	UnreadCount   int64                 `json:"unread_count"`
	LastMessageAt *time.Time            `json:"last_message_at,omitempty"`
	CreatedAt     time.Time             `json:"created_at"`
}

// ParticipantResponse is the participant response
type ParticipantResponse struct {
	UserID     uuid.UUID  `json:"user_id"`
	Username   string     `json:"username,omitempty"`
	AvatarURL  string     `json:"avatar_url,omitempty"`
	IsAdmin    bool       `json:"is_admin"`
	LastReadAt *time.Time `json:"last_read_at,omitempty"`
	JoinedAt   time.Time  `json:"joined_at"`
}

// AddParticipantsInput adds participants to group
type AddParticipantsInput struct {
	UserIDs []uuid.UUID `json:"user_ids" validate:"required,min=1"`
}

// ========================================
// Message DTOs
// ========================================

// SendMessageInput sends a message
type SendMessageInput struct {
	Content       string `json:"content" validate:"required,min=1,max=5000"`
	MessageType   string `json:"message_type,omitempty"` // text, image, file
	AttachmentURL string `json:"attachment_url,omitempty"`
}

// EditMessageInput edits a message
type EditMessageInput struct {
	Content string `json:"content" validate:"required,min=1,max=5000"`
}

// MessageResponse is the message response
type MessageResponse struct {
	ID             uuid.UUID `json:"id"`
	ConversationID uuid.UUID `json:"conversation_id"`
	SenderID       uuid.UUID `json:"sender_id"`
	SenderName     string    `json:"sender_name,omitempty"`
	SenderAvatar   string    `json:"sender_avatar,omitempty"`
	Content        string    `json:"content"`
	MessageType    string    `json:"message_type"`
	AttachmentURL  string    `json:"attachment_url,omitempty"`
	IsEdited       bool      `json:"is_edited"`
	CreatedAt      time.Time `json:"created_at"`
}
