package repositories

import (
	"context"

	"quester/internal/modules/messaging/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// MessageRepository handles message data access
type MessageRepository struct {
	db *gorm.DB
}

// NewMessageRepository creates a new message repository
func NewMessageRepository(db *gorm.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

// Create creates a new message
func (r *MessageRepository) Create(ctx context.Context, message *models.Message) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(message).Error
}

// FindByID finds a message by ID
func (r *MessageRepository) FindByID(ctx context.Context, tenantID, messageID uuid.UUID) (*models.Message, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var message models.Message
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, messageID).
		First(&message).Error
	return &message, err
}

// Update updates a message
func (r *MessageRepository) Update(ctx context.Context, tenantID uuid.UUID, message *models.Message) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, message.ID).
		Save(message).Error
}

// Delete soft deletes a message
func (r *MessageRepository) Delete(ctx context.Context, tenantID, messageID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, messageID).
		Delete(&models.Message{}).Error
}

// ListByConversation returns messages in a conversation
func (r *MessageRepository) ListByConversation(ctx context.Context, tenantID, conversationID uuid.UUID, page, pageSize int) ([]models.Message, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var messages []models.Message
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.Message{}).
		Where("tenant_id = ? AND conversation_id = ?", tenantID, conversationID).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND conversation_id = ?", tenantID, conversationID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&messages).Error

	return messages, total, err
}

// GetLatestMessage returns the latest message in a conversation
func (r *MessageRepository) GetLatestMessage(ctx context.Context, tenantID, conversationID uuid.UUID) (*models.Message, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var message models.Message
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND conversation_id = ?", tenantID, conversationID).
		Order("created_at DESC").
		First(&message).Error
	return &message, err
}

// Search searches messages
func (r *MessageRepository) Search(ctx context.Context, tenantID, userID uuid.UUID, query string, page, pageSize int) ([]models.Message, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var messages []models.Message
	var total int64

	offset := (page - 1) * pageSize

	// Get user's conversation IDs
	subquery := db.Model(&models.Participant{}).
		Select("conversation_id").
		Where("tenant_id = ? AND user_id = ?", tenantID, userID)

	db.WithContext(ctx).Model(&models.Message{}).
		Where("tenant_id = ? AND conversation_id IN (?) AND content ILIKE ?", tenantID, subquery, "%"+query+"%").
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND conversation_id IN (?) AND content ILIKE ?", tenantID, subquery, "%"+query+"%").
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&messages).Error

	return messages, total, err
}
