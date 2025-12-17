package services

import (
	"context"
	"quester/internal/modules/messaging/models"

	"github.com/google/uuid"
)

// ConversationRepository interface
type ConversationRepository interface {
	Create(ctx context.Context, conversation *models.Conversation) error
	FindByID(ctx context.Context, tenantID, conversationID uuid.UUID) (*models.Conversation, error)
	FindDirectConversation(ctx context.Context, tenantID, userID1, userID2 uuid.UUID) (*models.Conversation, error)
	ListByUser(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.Conversation, int64, error)
	AddParticipant(ctx context.Context, participant *models.Participant) error
	RemoveParticipant(ctx context.Context, tenantID, conversationID, userID uuid.UUID) error
	IsParticipant(ctx context.Context, tenantID, conversationID, userID uuid.UUID) (bool, error)
	UpdateLastMessageAt(ctx context.Context, tenantID, conversationID uuid.UUID) error
	UpdateLastRead(ctx context.Context, tenantID, conversationID, userID uuid.UUID) error
	GetUnreadCount(ctx context.Context, tenantID, conversationID, userID uuid.UUID) (int64, error)
}

// MessageRepository interface
type MessageRepository interface {
	Create(ctx context.Context, message *models.Message) error
	FindByID(ctx context.Context, tenantID, messageID uuid.UUID) (*models.Message, error)
	Update(ctx context.Context, tenantID uuid.UUID, message *models.Message) error
	Delete(ctx context.Context, tenantID, messageID uuid.UUID) error
	ListByConversation(ctx context.Context, tenantID, conversationID uuid.UUID, page, pageSize int) ([]models.Message, int64, error)
	GetLatestMessage(ctx context.Context, tenantID, conversationID uuid.UUID) (*models.Message, error)
	Search(ctx context.Context, tenantID, userID uuid.UUID, query string, page, pageSize int) ([]models.Message, int64, error)
}
