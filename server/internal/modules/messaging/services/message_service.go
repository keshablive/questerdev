package services

import (
	"context"
	"fmt"

	"quester/internal/modules/messaging/models"
	"quester/internal/shared/database"
	"quester/internal/shared/events"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// MessageService handles message business logic
type MessageService struct {
	messageRepo MessageRepository
	convRepo    ConversationRepository
	eventBus    *events.EventBus
	tm          database.TransactionManager
}

// NewMessageService creates a new message service
func NewMessageService(
	messageRepo MessageRepository,
	convRepo ConversationRepository,
	eventBus *events.EventBus,
	tm database.TransactionManager,
) *MessageService {
	return &MessageService{
		messageRepo: messageRepo,
		convRepo:    convRepo,
		eventBus:    eventBus,
		tm:          tm,
	}
}

// Send sends a message
func (s *MessageService) Send(ctx context.Context, tenantID, conversationID, senderID uuid.UUID, input *SendMessageInput) (*MessageResponse, error) {
	// Verify participant
	isParticipant, err := s.convRepo.IsParticipant(ctx, tenantID, conversationID, senderID)
	if err != nil {
		return nil, err
	}
	if !isParticipant {
		return nil, models.ErrNotParticipant
	}

	messageType := models.MessageTypeText
	if input.MessageType != "" {
		messageType = models.MessageType(input.MessageType)
	}

	message := &models.Message{
		TenantID:       tenantID,
		ConversationID: conversationID,
		SenderID:       senderID,
		Content:        input.Content,
		MessageType:    messageType,
		AttachmentURL:  input.AttachmentURL,
	}

	err = s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.messageRepo.Create(ctx, message); err != nil {
			return fmt.Errorf("failed to send message: %w", err)
		}

		// Update conversation last message timestamp
		if err := s.convRepo.UpdateLastMessageAt(ctx, tenantID, conversationID); err != nil {
			return fmt.Errorf("failed to update conversation timestamp: %w", err)
		}

		// Publish event for real-time
		if s.eventBus != nil {
			s.eventBus.Publish(ctx, events.EventMessageSent, tenantID, map[string]interface{}{
				"conversation_id": conversationID.String(),
				"message_id":      message.ID.String(),
				"sender_id":       senderID.String(),
				"content":         input.Content,
			})
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(message), nil
}

// ListByConversation returns messages in a conversation
func (s *MessageService) ListByConversation(ctx context.Context, tenantID, conversationID, userID uuid.UUID, page, pageSize int) ([]MessageResponse, int64, error) {
	// Verify participant
	isParticipant, err := s.convRepo.IsParticipant(ctx, tenantID, conversationID, userID)
	if err != nil {
		return nil, 0, err
	}
	if !isParticipant {
		return nil, 0, models.ErrNotParticipant
	}

	messages, total, err := s.messageRepo.ListByConversation(ctx, tenantID, conversationID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]MessageResponse, len(messages))
	for i, m := range messages {
		responses[i] = *s.toResponse(&m)
	}

	return responses, total, nil
}

// Edit edits a message
func (s *MessageService) Edit(ctx context.Context, tenantID, messageID, userID uuid.UUID, input *EditMessageInput) (*MessageResponse, error) {
	var message *models.Message

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		var err error
		message, err = s.messageRepo.FindByID(ctx, tenantID, messageID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return models.ErrMessageNotFound
			}
			return err
		}

		if message.SenderID != userID {
			return fmt.Errorf("unauthorized")
		}

		message.Content = input.Content
		message.IsEdited = true

		if err := s.messageRepo.Update(ctx, tenantID, message); err != nil {
			return fmt.Errorf("failed to edit message: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(message), nil
}

// Delete deletes a message
func (s *MessageService) Delete(ctx context.Context, tenantID, messageID, userID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		message, err := s.messageRepo.FindByID(ctx, tenantID, messageID)
		if err != nil {
			return models.ErrMessageNotFound
		}

		if message.SenderID != userID {
			return fmt.Errorf("unauthorized")
		}

		return s.messageRepo.Delete(ctx, tenantID, messageID)
	})
}

// Search searches messages
func (s *MessageService) Search(ctx context.Context, tenantID, userID uuid.UUID, query string, page, pageSize int) ([]MessageResponse, int64, error) {
	messages, total, err := s.messageRepo.Search(ctx, tenantID, userID, query, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]MessageResponse, len(messages))
	for i, m := range messages {
		responses[i] = *s.toResponse(&m)
	}

	return responses, total, nil
}

func (s *MessageService) toResponse(message *models.Message) *MessageResponse {
	return &MessageResponse{
		ID:             message.ID,
		ConversationID: message.ConversationID,
		SenderID:       message.SenderID,
		Content:        message.Content,
		MessageType:    string(message.MessageType),
		AttachmentURL:  message.AttachmentURL,
		IsEdited:       message.IsEdited,
		CreatedAt:      message.CreatedAt,
	}
}
