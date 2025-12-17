package services

import (
	"context"
	"fmt"
	"time"

	"quester/internal/modules/quest/models"
	"quester/internal/shared/database"
	"quester/internal/shared/events"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ProgressService handles progress tracking business logic
type ProgressService struct {
	questRepo      QuestRepository
	stepRepo       StepRepository
	enrollmentRepo EnrollmentRepository
	progressRepo   ProgressRepository
	eventBus       *events.EventBus
	tm             database.TransactionManager
}

// NewProgressService creates a new progress service
func NewProgressService(
	questRepo QuestRepository,
	stepRepo StepRepository,
	enrollmentRepo EnrollmentRepository,
	progressRepo ProgressRepository,
	eventBus *events.EventBus,
	tm database.TransactionManager,
) *ProgressService {
	return &ProgressService{
		questRepo:      questRepo,
		stepRepo:       stepRepo,
		enrollmentRepo: enrollmentRepo,
		progressRepo:   progressRepo,
		eventBus:       eventBus,
		tm:             tm,
	}
}

// GetProgress gets a user's progress on a quest
func (s *ProgressService) GetProgress(ctx context.Context, tenantID, userID, questID uuid.UUID) (*ProgressResponse, error) {
	// Get enrollment
	enrollment, err := s.enrollmentRepo.FindByUserAndQuest(ctx, tenantID, userID, questID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrNotEnrolled
		}
		return nil, fmt.Errorf("failed to find enrollment: %w", err)
	}

	// Get quest with steps
	quest, err := s.questRepo.FindByID(ctx, tenantID, questID)
	if err != nil {
		return nil, fmt.Errorf("failed to find quest: %w", err)
	}

	// Get user's progress for all steps
	progressList, err := s.progressRepo.FindByUserAndQuest(ctx, tenantID, userID, questID)
	if err != nil {
		return nil, fmt.Errorf("failed to get progress: %w", err)
	}

	// Map step progress
	progressMap := make(map[uuid.UUID]*models.Progress)
	for i := range progressList {
		progressMap[progressList[i].StepID] = &progressList[i]
	}

	// Build step responses with progress
	stepResponses := make([]StepProgressResponse, len(quest.Steps))
	completedCount := 0
	for i, step := range quest.Steps {
		isCompleted := false
		isLocked := false
		var completedAt *time.Time

		if p, ok := progressMap[step.ID]; ok {
			isCompleted = p.IsCompleted
			completedAt = p.CompletedAt
			if isCompleted {
				completedCount++
			}
		}

		// Check if locked (sequential mode: previous step not completed)
		if quest.IsSequential && i > 0 {
			prevStep := quest.Steps[i-1]
			if prevP, ok := progressMap[prevStep.ID]; !ok || !prevP.IsCompleted {
				isLocked = true
			}
		}

		stepResponses[i] = StepProgressResponse{
			StepID:      step.ID,
			Title:       step.Title,
			Order:       step.Order,
			IsCompleted: isCompleted,
			IsLocked:    isLocked,
			CompletedAt: completedAt,
		}
	}

	progressPct := 0
	if len(quest.Steps) > 0 {
		progressPct = (completedCount * 100) / len(quest.Steps)
	}

	return &ProgressResponse{
		QuestID:        questID,
		Status:         string(enrollment.Status),
		CurrentStep:    enrollment.CurrentStep,
		CompletedSteps: completedCount,
		TotalSteps:     len(quest.Steps),
		ProgressPct:    progressPct,
		Steps:          stepResponses,
	}, nil
}

// CompleteStep marks a step as complete
func (s *ProgressService) CompleteStep(ctx context.Context, tenantID, userID, questID, stepID uuid.UUID) (*CompleteStepResponse, error) {
	// Get enrollment
	enrollment, err := s.enrollmentRepo.FindByUserAndQuest(ctx, tenantID, userID, questID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrNotEnrolled
		}
		return nil, fmt.Errorf("failed to find enrollment: %w", err)
	}

	// Cannot complete if quest already done
	if enrollment.Status == models.EnrollmentStatusCompleted {
		return nil, models.ErrQuestAlreadyComplete
	}

	// Get quest and step
	quest, err := s.questRepo.FindByID(ctx, tenantID, questID)
	if err != nil {
		return nil, fmt.Errorf("failed to find quest: %w", err)
	}

	step, err := s.stepRepo.FindByID(ctx, tenantID, stepID)
	if err != nil {
		return nil, models.ErrStepNotFound
	}

	// Verify step belongs to quest
	if step.QuestID != questID {
		return nil, models.ErrStepNotFound
	}

	// Check sequential order if required
	if quest.IsSequential {
		steps, err := s.stepRepo.FindByQuestID(ctx, tenantID, questID)
		if err != nil {
			return nil, fmt.Errorf("failed to get steps: %w", err)
		}

		for _, st := range steps {
			if st.ID == stepID {
				break
			}
			// Check if this step is completed
			prevProgress, findErr := s.progressRepo.FindByUserAndStep(ctx, tenantID, userID, st.ID)
			if findErr == gorm.ErrRecordNotFound || (prevProgress != nil && !prevProgress.IsCompleted) {
				return nil, models.ErrPreviousStepRequired
			}
		}
	}

	var totalXP int
	var coinsEarned int
	var questComplete bool
	var progress *models.Progress
	var created bool

	err = s.tm.Do(ctx, func(ctx context.Context) error {
		// Get or create progress
		var err error
		progress, created, err = s.progressRepo.FindOrCreate(ctx, tenantID, userID, questID, stepID)
		if err != nil {
			return fmt.Errorf("failed to get/create progress: %w", err)
		}

		// Already completed?
		if !created && progress.IsCompleted {
			return nil
		}

		// Mark as complete
		if err := s.progressRepo.MarkComplete(ctx, tenantID, progress.ID); err != nil {
			return fmt.Errorf("failed to mark complete: %w", err)
		}

		// Update enrollment
		enrollment.CompletedSteps++
		enrollment.CurrentStep = step.Order + 1

		// Check if quest is complete
		totalXP = step.XPReward
		coinsEarned = 0

		completedCount, err := s.progressRepo.CountCompleted(ctx, tenantID, userID, questID)
		if err != nil {
			return fmt.Errorf("failed to count completed: %w", err)
		}

		if int(completedCount) >= enrollment.TotalSteps {
			// Quest complete!
			questComplete = true
			now := time.Now()
			enrollment.Status = models.EnrollmentStatusCompleted
			enrollment.FinishedAt = &now
			totalXP += quest.XPReward
			coinsEarned = quest.CoinReward
		}

		// Save enrollment update
		if err := s.enrollmentRepo.Update(ctx, tenantID, enrollment); err != nil {
			return fmt.Errorf("failed to update enrollment: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	// Helper struct for return to avoid nil pointer issues if progress check returned early
	if !created && progress.IsCompleted {
		return &CompleteStepResponse{
			StepID:        stepID,
			StepTitle:     step.Title,
			XPEarned:      0, // No XP for re-completing
			QuestComplete: enrollment.Status == models.EnrollmentStatusCompleted,
		}, nil
	}

	// Publish step completed event
	if s.eventBus != nil {
		s.eventBus.Publish(ctx, events.EventStepCompleted, tenantID, map[string]interface{}{
			"user_id":    userID.String(),
			"quest_id":   questID.String(),
			"step_id":    stepID.String(),
			"step_title": step.Title,
			"xp_earned":  step.XPReward,
		})

		// Emit XP Gained (Step Reward)
		if step.XPReward > 0 {
			s.eventBus.Publish(ctx, events.EventXPGained, tenantID, map[string]interface{}{
				"user_id":   userID.String(),
				"amount":    step.XPReward,
				"source":    "quest_step",
				"source_id": stepID.String(),
			})
		}

		// Publish quest completed event if done
		if questComplete {
			s.eventBus.Publish(ctx, events.EventQuestCompleted, tenantID, map[string]interface{}{
				"user_id":      userID.String(),
				"quest_id":     questID.String(),
				"quest_title":  quest.Title,
				"xp_earned":    quest.XPReward,
				"coins_earned": quest.CoinReward,
			})

			// Emit XP Gained (Quest Reward)
			if quest.XPReward > 0 {
				s.eventBus.Publish(ctx, events.EventXPGained, tenantID, map[string]interface{}{
					"user_id":   userID.String(),
					"amount":    quest.XPReward,
					"source":    "quest_completion",
					"source_id": quest.ID.String(),
				})
			}
		}
	}

	return &CompleteStepResponse{
		StepID:        stepID,
		StepTitle:     step.Title,
		XPEarned:      step.XPReward,
		QuestComplete: questComplete,
		TotalXP:       totalXP,
		CoinsEarned:   coinsEarned,
	}, nil
}
