package services

import (
	"context"
	"fmt"

	"quester/internal/modules/quest/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
)

// StepService handles step business logic
type StepService struct {
	questRepo QuestRepository
	stepRepo  StepRepository
	tm        database.TransactionManager
}

// NewStepService creates a new step service
func NewStepService(
	questRepo QuestRepository,
	stepRepo StepRepository,
	tm database.TransactionManager,
) *StepService {
	return &StepService{
		questRepo: questRepo,
		stepRepo:  stepRepo,
		tm:        tm,
	}
}

// Create creates a new step in a quest
func (s *StepService) Create(ctx context.Context, tenantID, questID uuid.UUID, input *CreateStepInput) (*StepResponse, error) {
	// Verify quest exists
	_, err := s.questRepo.FindByID(ctx, tenantID, questID)
	if err != nil {
		return nil, models.ErrQuestNotFound
	}

	// Get order
	order := 0
	if input.Order != nil {
		order = *input.Order
	} else {
		// Auto-assign next order
		nextOrder, err := s.stepRepo.GetNextOrder(ctx, tenantID, questID)
		if err != nil {
			return nil, fmt.Errorf("failed to get next order: %w", err)
		}
		order = nextOrder
	}

	stepType := models.StepTypeAction
	if input.StepType != "" {
		stepType = models.StepType(input.StepType)
	}

	step := &models.Step{
		TenantID:    tenantID,
		QuestID:     questID,
		Title:       input.Title,
		Description: input.Description,
		Order:       order,
		XPReward:    input.XPReward,
		StepType:    stepType,
		ContentURL:  input.ContentURL,
		ContentData: input.ContentData,
	}

	err = s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.stepRepo.Create(ctx, step); err != nil {
			return fmt.Errorf("failed to create step: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return ToStepResponse(step), nil
}

// List lists all steps in a quest
func (s *StepService) List(ctx context.Context, tenantID, questID uuid.UUID) ([]StepResponse, error) {
	steps, err := s.stepRepo.FindByQuestID(ctx, tenantID, questID)
	if err != nil {
		return nil, fmt.Errorf("failed to list steps: %w", err)
	}

	responses := make([]StepResponse, len(steps))
	for i, step := range steps {
		responses[i] = *ToStepResponse(&step)
	}

	return responses, nil
}

// Update updates a step
func (s *StepService) Update(ctx context.Context, tenantID, questID, stepID uuid.UUID, input *UpdateStepInput) (*StepResponse, error) {
	step, err := s.stepRepo.FindByID(ctx, tenantID, stepID)
	if err != nil {
		return nil, models.ErrStepNotFound
	}

	// Verify step belongs to quest
	if step.QuestID != questID {
		return nil, models.ErrStepNotFound
	}

	// Apply updates
	if input.Title != nil {
		step.Title = *input.Title
	}
	if input.Description != nil {
		step.Description = *input.Description
	}
	if input.XPReward != nil {
		step.XPReward = *input.XPReward
	}
	if input.StepType != nil {
		step.StepType = models.StepType(*input.StepType)
	}
	if input.ContentURL != nil {
		step.ContentURL = *input.ContentURL
	}
	if input.ContentData != nil {
		step.ContentData = *input.ContentData
	}

	err = s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.stepRepo.Update(ctx, tenantID, step); err != nil {
			return fmt.Errorf("failed to update step: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return ToStepResponse(step), nil
}

// Delete soft deletes a step
func (s *StepService) Delete(ctx context.Context, tenantID, questID, stepID uuid.UUID) error {
	step, err := s.stepRepo.FindByID(ctx, tenantID, stepID)
	if err != nil {
		return models.ErrStepNotFound
	}

	// Verify step belongs to quest
	if step.QuestID != questID {
		return models.ErrStepNotFound
	}

	return s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.stepRepo.Delete(ctx, tenantID, stepID); err != nil {
			return fmt.Errorf("failed to delete step: %w", err)
		}
		return nil
	})
}

// Reorder reorders steps in a quest
func (s *StepService) Reorder(ctx context.Context, tenantID, questID uuid.UUID, input *ReorderStepsInput) error {
	// Verify quest exists
	_, err := s.questRepo.FindByID(ctx, tenantID, questID)
	if err != nil {
		return models.ErrQuestNotFound
	}

	return s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.stepRepo.Reorder(ctx, tenantID, questID, input.StepIDs); err != nil {
			return fmt.Errorf("failed to reorder steps: %w", err)
		}
		return nil
	})
}
