package services

import (
	"context"
	"fmt"

	"quester/internal/modules/messaging/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ConversationService handles conversation business logic
type ConversationService struct {
	convRepo    ConversationRepository
	messageRepo MessageRepository
	tm          database.TransactionManager
}

// NewConversationService creates a new conversation service
func NewConversationService(convRepo ConversationRepository, messageRepo MessageRepository, tm database.TransactionManager) *ConversationService {
	return &ConversationService{
		convRepo:    convRepo,
		messageRepo: messageRepo,
		tm:          tm,
	}
}

// CreateDirect creates a direct message conversation
func (s *ConversationService) CreateDirect(ctx context.Context, tenantID, userID uuid.UUID, input *CreateDirectConversationInput) (*ConversationResponse, error) {
	if userID == input.UserID {
		return nil, models.ErrCannotDMSelf
	}

	var conversation *models.Conversation

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		// Check for existing DM
		existing, err := s.convRepo.FindDirectConversation(ctx, tenantID, userID, input.UserID)
		if err == nil {
			conversation = existing
			return nil
		}

		// Create new conversation
		conversation = &models.Conversation{
			TenantID:  tenantID,
			Type:      models.ConversationTypeDirect,
			CreatorID: userID,
			Participants: []models.Participant{
				{TenantID: tenantID, UserID: userID},
				{TenantID: tenantID, UserID: input.UserID},
			},
		}

		if err := s.convRepo.Create(ctx, conversation); err != nil {
			return fmt.Errorf("failed to create conversation: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(ctx, tenantID, userID, conversation)
}

// CreateGroup creates a group conversation
func (s *ConversationService) CreateGroup(ctx context.Context, tenantID, userID uuid.UUID, input *CreateGroupConversationInput) (*ConversationResponse, error) {
	var conversation *models.Conversation

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		// Build participants list
		participants := make([]models.Participant, 0, len(input.ParticipantIDs)+1)
		participants = append(participants, models.Participant{
			TenantID: tenantID,
			UserID:   userID,
			IsAdmin:  true, // Creator is admin
		})

		for _, pID := range input.ParticipantIDs {
			if pID != userID { // Avoid duplicate
				participants = append(participants, models.Participant{
					TenantID: tenantID,
					UserID:   pID,
				})
			}
		}

		conversation = &models.Conversation{
			TenantID:     tenantID,
			Type:         models.ConversationTypeGroup,
			Name:         input.Name,
			ImageURL:     input.ImageURL,
			CreatorID:    userID,
			Participants: participants,
		}

		if err := s.convRepo.Create(ctx, conversation); err != nil {
			return fmt.Errorf("failed to create group: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(ctx, tenantID, userID, conversation)
}

// GetByID returns a conversation by ID
func (s *ConversationService) GetByID(ctx context.Context, tenantID, conversationID, userID uuid.UUID) (*ConversationResponse, error) {
	// Verify participant
	isParticipant, err := s.convRepo.IsParticipant(ctx, tenantID, conversationID, userID)
	if err != nil {
		return nil, err
	}
	if !isParticipant {
		return nil, models.ErrNotParticipant
	}

	conversation, err := s.convRepo.FindByID(ctx, tenantID, conversationID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrConversationNotFound
		}
		return nil, err
	}

	return s.toResponse(ctx, tenantID, userID, conversation)
}

// List returns conversations for a user
func (s *ConversationService) List(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]ConversationResponse, int64, error) {
	conversations, total, err := s.convRepo.ListByUser(ctx, tenantID, userID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]ConversationResponse, len(conversations))
	for i, c := range conversations {
		resp, _ := s.toResponse(ctx, tenantID, userID, &c)
		responses[i] = *resp
	}

	return responses, total, nil
}

// MarkAsRead marks conversation as read
func (s *ConversationService) MarkAsRead(ctx context.Context, tenantID, conversationID, userID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		return s.convRepo.UpdateLastRead(ctx, tenantID, conversationID, userID)
	})
}

// AddParticipants adds participants to a group
func (s *ConversationService) AddParticipants(ctx context.Context, tenantID, conversationID, userID uuid.UUID, input *AddParticipantsInput) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		conversation, err := s.convRepo.FindByID(ctx, tenantID, conversationID)
		if err != nil {
			return models.ErrConversationNotFound
		}

		if conversation.Type != models.ConversationTypeGroup {
			return fmt.Errorf("cannot add participants to direct conversation")
		}

		for _, pID := range input.UserIDs {
			participant := &models.Participant{
				TenantID:       tenantID,
				ConversationID: conversationID,
				UserID:         pID,
			}
			s.convRepo.AddParticipant(ctx, participant)
		}

		return nil
	})
}

// LeaveGroup removes user from a group
func (s *ConversationService) LeaveGroup(ctx context.Context, tenantID, conversationID, userID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		return s.convRepo.RemoveParticipant(ctx, tenantID, conversationID, userID)
	})
}

func (s *ConversationService) toResponse(ctx context.Context, tenantID, userID uuid.UUID, conv *models.Conversation) (*ConversationResponse, error) {
	participants := make([]ParticipantResponse, len(conv.Participants))
	for i, p := range conv.Participants {
		participants[i] = ParticipantResponse{
			UserID:     p.UserID,
			IsAdmin:    p.IsAdmin,
			LastReadAt: p.LastReadAt,
			JoinedAt:   p.JoinedAt,
		}
	}

	// Get unread count
	unreadCount, _ := s.convRepo.GetUnreadCount(ctx, tenantID, conv.ID, userID)

	// Get latest message
	var lastMessage *MessageResponse
	msg, err := s.messageRepo.GetLatestMessage(ctx, tenantID, conv.ID)
	if err == nil {
		lastMessage = &MessageResponse{
			ID:             msg.ID,
			ConversationID: msg.ConversationID,
			SenderID:       msg.SenderID,
			Content:        msg.Content,
			MessageType:    string(msg.MessageType),
			AttachmentURL:  msg.AttachmentURL,
			IsEdited:       msg.IsEdited,
			CreatedAt:      msg.CreatedAt,
		}
	}

	return &ConversationResponse{
		ID:            conv.ID,
		Type:          string(conv.Type),
		Name:          conv.Name,
		ImageURL:      conv.ImageURL,
		Participants:  participants,
		LastMessage:   lastMessage,
		UnreadCount:   unreadCount,
		LastMessageAt: conv.LastMessageAt,
		CreatedAt:     conv.CreatedAt,
	}, nil
}
