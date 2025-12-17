package repositories

import (
	"context"
	"time"

	"quester/internal/modules/messaging/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ConversationRepository handles conversation data access
type ConversationRepository struct {
	db *gorm.DB
}

// NewConversationRepository creates a new conversation repository
func NewConversationRepository(db *gorm.DB) *ConversationRepository {
	return &ConversationRepository{db: db}
}

// Create creates a new conversation with participants
func (r *ConversationRepository) Create(ctx context.Context, conversation *models.Conversation) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(conversation).Error
}

// FindByID finds a conversation by ID
func (r *ConversationRepository) FindByID(ctx context.Context, tenantID, conversationID uuid.UUID) (*models.Conversation, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var conversation models.Conversation
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, conversationID).
		Preload("Participants").
		First(&conversation).Error
	return &conversation, err
}

// FindDirectConversation finds existing DM between two users
func (r *ConversationRepository) FindDirectConversation(ctx context.Context, tenantID, userID1, userID2 uuid.UUID) (*models.Conversation, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var conversation models.Conversation

	// Find conversation where both users are participants and type is direct
	subquery1 := db.Model(&models.Participant{}).
		Select("conversation_id").
		Where("tenant_id = ? AND user_id = ?", tenantID, userID1)

	subquery2 := db.Model(&models.Participant{}).
		Select("conversation_id").
		Where("tenant_id = ? AND user_id = ?", tenantID, userID2)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND type = ? AND id IN (?) AND id IN (?)",
			tenantID, models.ConversationTypeDirect, subquery1, subquery2).
		Preload("Participants").
		First(&conversation).Error

	return &conversation, err
}

// ListByUser returns conversations for a user
func (r *ConversationRepository) ListByUser(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.Conversation, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var conversations []models.Conversation
	var total int64

	offset := (page - 1) * pageSize

	// Subquery for user's conversation IDs
	subquery := db.Model(&models.Participant{}).
		Select("conversation_id").
		Where("tenant_id = ? AND user_id = ?", tenantID, userID)

	db.WithContext(ctx).Model(&models.Conversation{}).
		Where("tenant_id = ? AND id IN (?)", tenantID, subquery).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id IN (?)", tenantID, subquery).
		Preload("Participants").
		Order("last_message_at DESC NULLS LAST").
		Offset(offset).Limit(pageSize).
		Find(&conversations).Error

	return conversations, total, err
}

// AddParticipant adds a participant to a conversation
func (r *ConversationRepository) AddParticipant(ctx context.Context, participant *models.Participant) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(participant).Error
}

// RemoveParticipant removes a participant from a conversation
func (r *ConversationRepository) RemoveParticipant(ctx context.Context, tenantID, conversationID, userID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND conversation_id = ? AND user_id = ?", tenantID, conversationID, userID).
		Delete(&models.Participant{}).Error
}

// IsParticipant checks if user is a participant
func (r *ConversationRepository) IsParticipant(ctx context.Context, tenantID, conversationID, userID uuid.UUID) (bool, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).Model(&models.Participant{}).
		Where("tenant_id = ? AND conversation_id = ? AND user_id = ?", tenantID, conversationID, userID).
		Count(&count).Error
	return count > 0, err
}

// UpdateLastMessageAt updates the last message timestamp
func (r *ConversationRepository) UpdateLastMessageAt(ctx context.Context, tenantID, conversationID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	now := time.Now()
	return db.WithContext(ctx).Model(&models.Conversation{}).
		Where("tenant_id = ? AND id = ?", tenantID, conversationID).
		Update("last_message_at", now).Error
}

// UpdateLastRead updates the last read timestamp for a participant
func (r *ConversationRepository) UpdateLastRead(ctx context.Context, tenantID, conversationID, userID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	now := time.Now()
	return db.WithContext(ctx).Model(&models.Participant{}).
		Where("tenant_id = ? AND conversation_id = ? AND user_id = ?", tenantID, conversationID, userID).
		Update("last_read_at", now).Error
}

// GetUnreadCount returns unread message count for a user
func (r *ConversationRepository) GetUnreadCount(ctx context.Context, tenantID, conversationID, userID uuid.UUID) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var participant models.Participant
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND conversation_id = ? AND user_id = ?", tenantID, conversationID, userID).
		First(&participant).Error
	if err != nil {
		return 0, err
	}

	var count int64
	query := db.WithContext(ctx).Model(&models.Message{}).
		Where("tenant_id = ? AND conversation_id = ?", tenantID, conversationID)

	if participant.LastReadAt != nil {
		query = query.Where("created_at > ?", participant.LastReadAt)
	}

	err = query.Count(&count).Error
	return count, err
}
