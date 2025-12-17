package services

import (
	"context"
	"fmt"

	"quester/internal/modules/quest/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
)

// QuestService handles quest business logic
type QuestService struct {
	questRepo      QuestRepository
	stepRepo       StepRepository
	enrollmentRepo EnrollmentRepository
	tm             database.TransactionManager
}

// NewQuestService creates a new quest service
func NewQuestService(
	questRepo QuestRepository,
	stepRepo StepRepository,
	enrollmentRepo EnrollmentRepository,
	tm database.TransactionManager,
) *QuestService {
	return &QuestService{
		questRepo:      questRepo,
		stepRepo:       stepRepo,
		enrollmentRepo: enrollmentRepo,
		tm:             tm,
	}
}

// Create creates a new quest (as draft)
func (s *QuestService) Create(ctx context.Context, tenantID, userID uuid.UUID, input *CreateQuestInput) (*QuestResponse, error) {
	questType := models.QuestTypeStandard
	if input.Type != "" {
		questType = models.QuestType(input.Type)
	}

	isSequential := true
	if input.IsSequential != nil {
		isSequential = *input.IsSequential
	}

	quest := &models.Quest{
		TenantID:     tenantID,
		Title:        input.Title,
		Description:  input.Description,
		ImageURL:     input.ImageURL,
		Type:         questType,
		Difficulty:   input.Difficulty,
		XPReward:     input.XPReward,
		CoinReward:   input.CoinReward,
		IsActive:     true,
		IsPublished:  false, // Start as draft
		IsSequential: isSequential,
		MaxEnrollees: input.MaxEnrollees,
		TimeLimit:    input.TimeLimit,
		CreatedBy:    userID,
	}

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.questRepo.Create(ctx, quest); err != nil {
			return fmt.Errorf("failed to create quest: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return ToQuestResponse(quest, 0), nil
}

// GetByID retrieves a quest by ID
func (s *QuestService) GetByID(ctx context.Context, tenantID, questID uuid.UUID) (*QuestResponse, error) {
	quest, err := s.questRepo.FindByID(ctx, tenantID, questID)
	if err != nil {
		return nil, fmt.Errorf("failed to find quest: %w", err)
	}

	enrolleeCount, err := s.questRepo.CountEnrollees(ctx, tenantID, questID)
	if err != nil {
		return nil, fmt.Errorf("failed to count enrollees: %w", err)
	}

	return ToQuestResponse(quest, int(enrolleeCount)), nil
}

// List lists published quests for players
func (s *QuestService) List(ctx context.Context, tenantID uuid.UUID, params *ListQuestsParams) ([]QuestResponse, int64, error) {
	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.PageSize
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}

	quests, total, err := s.questRepo.FindPublished(ctx, tenantID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list quests: %w", err)
	}

	responses := make([]QuestResponse, len(quests))
	for i, quest := range quests {
		enrolleeCount, _ := s.questRepo.CountEnrollees(ctx, tenantID, quest.ID)
		responses[i] = *ToQuestResponse(&quest, int(enrolleeCount))
	}

	return responses, total, nil
}

// ListAdmin lists all quests (including drafts) for admins
func (s *QuestService) ListAdmin(ctx context.Context, tenantID uuid.UUID, params *ListQuestsParams) ([]QuestResponse, int64, error) {
	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.PageSize
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}

	quests, total, err := s.questRepo.FindAll(ctx, tenantID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list quests: %w", err)
	}

	responses := make([]QuestResponse, len(quests))
	for i, quest := range quests {
		enrolleeCount, _ := s.questRepo.CountEnrollees(ctx, tenantID, quest.ID)
		responses[i] = *ToQuestResponse(&quest, int(enrolleeCount))
	}

	return responses, total, nil
}

// Update updates a quest
func (s *QuestService) Update(ctx context.Context, tenantID, questID uuid.UUID, input *UpdateQuestInput) (*QuestResponse, error) {
	quest, err := s.questRepo.FindByID(ctx, tenantID, questID)
	if err != nil {
		return nil, fmt.Errorf("failed to find quest: %w", err)
	}

	// Apply updates
	if input.Title != nil {
		quest.Title = *input.Title
	}
	if input.Description != nil {
		quest.Description = *input.Description
	}
	if input.ImageURL != nil {
		quest.ImageURL = *input.ImageURL
	}
	if input.Type != nil {
		quest.Type = models.QuestType(*input.Type)
	}
	if input.Difficulty != nil {
		quest.Difficulty = *input.Difficulty
	}
	if input.XPReward != nil {
		quest.XPReward = *input.XPReward
	}
	if input.CoinReward != nil {
		quest.CoinReward = *input.CoinReward
	}
	if input.IsSequential != nil {
		quest.IsSequential = *input.IsSequential
	}
	if input.MaxEnrollees != nil {
		quest.MaxEnrollees = input.MaxEnrollees
	}
	if input.TimeLimit != nil {
		quest.TimeLimit = input.TimeLimit
	}
	if input.IsActive != nil {
		quest.IsActive = *input.IsActive
	}

	var enrolleeCount int64
	err = s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.questRepo.Update(ctx, tenantID, quest); err != nil {
			return fmt.Errorf("failed to update quest: %w", err)
		}
		enrolleeCount, _ = s.questRepo.CountEnrollees(ctx, tenantID, questID)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return ToQuestResponse(quest, int(enrolleeCount)), nil
}

// Delete soft deletes a quest
func (s *QuestService) Delete(ctx context.Context, tenantID, questID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.questRepo.Delete(ctx, tenantID, questID); err != nil {
			return fmt.Errorf("failed to delete quest: %w", err)
		}
		return nil
	})
}

// Publish publishes a quest (must have at least one step)
func (s *QuestService) Publish(ctx context.Context, tenantID, questID uuid.UUID) error {
	// Check if quest exists
	quest, err := s.questRepo.FindByID(ctx, tenantID, questID)
	if err != nil {
		return fmt.Errorf("failed to find quest: %w", err)
	}

	// Check if quest has steps
	stepCount, err := s.stepRepo.CountByQuestID(ctx, tenantID, questID)
	if err != nil {
		return fmt.Errorf("failed to count steps: %w", err)
	}
	if stepCount == 0 {
		return models.ErrNoStepsToPublish
	}

	// Already published?
	if quest.IsPublished {
		return nil
	}

	return s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.questRepo.Publish(ctx, tenantID, questID); err != nil {
			return fmt.Errorf("failed to publish quest: %w", err)
		}
		return nil
	})
}

// Unpublish unpublishes a quest
func (s *QuestService) Unpublish(ctx context.Context, tenantID, questID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.questRepo.Unpublish(ctx, tenantID, questID); err != nil {
			return fmt.Errorf("failed to unpublish quest: %w", err)
		}
		return nil
	})
}
