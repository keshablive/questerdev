package services

import (
	"context"
	"fmt"

	"quester/internal/modules/quest/models"
	"quester/internal/shared/database"
	"quester/internal/shared/events"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// EnrollmentService handles enrollment business logic
type EnrollmentService struct {
	questRepo      QuestRepository
	stepRepo       StepRepository
	enrollmentRepo EnrollmentRepository
	eventBus       *events.EventBus
	tm             database.TransactionManager
}

// NewEnrollmentService creates a new enrollment service
func NewEnrollmentService(
	questRepo QuestRepository,
	stepRepo StepRepository,
	enrollmentRepo EnrollmentRepository,
	eventBus *events.EventBus,
	tm database.TransactionManager,
) *EnrollmentService {
	return &EnrollmentService{
		questRepo:      questRepo,
		stepRepo:       stepRepo,
		enrollmentRepo: enrollmentRepo,
		eventBus:       eventBus,
		tm:             tm,
	}
}

// Enroll enrolls a user in a quest
func (s *EnrollmentService) Enroll(ctx context.Context, tenantID, userID, questID uuid.UUID) (*EnrollmentResponse, error) {
	// Get quest
	quest, err := s.questRepo.FindByID(ctx, tenantID, questID)
	if err != nil {
		return nil, models.ErrQuestNotFound
	}

	// Check if published
	if !quest.IsPublished {
		return nil, models.ErrQuestNotPublished
	}

	// Check if already enrolled
	existing, err := s.enrollmentRepo.FindByUserAndQuest(ctx, tenantID, userID, questID)
	if err == nil && existing != nil {
		// Already enrolled - return existing
		if existing.Status != models.EnrollmentStatusAbandoned {
			return nil, models.ErrAlreadyEnrolled
		}
		// Re-enroll if previously abandoned
		existing.Status = models.EnrollmentStatusInProgress
		existing.CompletedSteps = 0
		existing.CurrentStep = 0
		if err := s.enrollmentRepo.Update(ctx, tenantID, existing); err != nil {
			return nil, fmt.Errorf("failed to re-enroll: %w", err)
		}
		return ToEnrollmentResponse(existing), nil
	}

	// Check enrollment limit
	if quest.MaxEnrollees != nil {
		count, err := s.enrollmentRepo.CountByQuestID(ctx, tenantID, questID)
		if err != nil {
			return nil, fmt.Errorf("failed to count enrollees: %w", err)
		}
		if int(count) >= *quest.MaxEnrollees {
			return nil, models.ErrQuestFull
		}
	}

	// Count steps for this quest
	stepCount, err := s.stepRepo.CountByQuestID(ctx, tenantID, questID)
	if err != nil {
		return nil, fmt.Errorf("failed to count steps: %w", err)
	}

	// Create enrollment
	enrollment := &models.Enrollment{
		TenantID:       tenantID,
		UserID:         userID,
		QuestID:        questID,
		Status:         models.EnrollmentStatusInProgress,
		CurrentStep:    0,
		CompletedSteps: 0,
		TotalSteps:     int(stepCount),
	}

	err = s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.enrollmentRepo.Create(ctx, enrollment); err != nil {
			return fmt.Errorf("failed to create enrollment: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	// Publish event for feedback loop
	if s.eventBus != nil {
		s.eventBus.Publish(ctx, "quest.enrolled", tenantID, map[string]interface{}{
			"user_id":     userID.String(),
			"quest_id":    questID.String(),
			"quest_title": quest.Title,
		})
	}

	enrollment.Quest = quest
	return ToEnrollmentResponse(enrollment), nil
}

// GetMyQuests gets all of a user's enrolled quests
func (s *EnrollmentService) GetMyQuests(ctx context.Context, tenantID, userID uuid.UUID) ([]EnrollmentResponse, error) {
	enrollments, err := s.enrollmentRepo.FindByUserID(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get enrollments: %w", err)
	}

	responses := make([]EnrollmentResponse, len(enrollments))
	for i, enrollment := range enrollments {
		responses[i] = *ToEnrollmentResponse(&enrollment)
	}

	return responses, nil
}

// Abandon abandons a quest enrollment
func (s *EnrollmentService) Abandon(ctx context.Context, tenantID, userID, questID uuid.UUID) error {
	enrollment, err := s.enrollmentRepo.FindByUserAndQuest(ctx, tenantID, userID, questID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return models.ErrNotEnrolled
		}
		return fmt.Errorf("failed to find enrollment: %w", err)
	}

	// Cannot abandon completed quest
	if enrollment.Status == models.EnrollmentStatusCompleted {
		return models.ErrQuestAlreadyComplete
	}

	// Update status to abandoned
	err = s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.enrollmentRepo.UpdateStatus(ctx, tenantID, enrollment.ID, models.EnrollmentStatusAbandoned); err != nil {
			return fmt.Errorf("failed to abandon enrollment: %w", err)
		}
		return nil
	})

	if err != nil {
		return err
	}

	// Publish event
	if s.eventBus != nil {
		s.eventBus.Publish(ctx, "quest.abandoned", tenantID, map[string]interface{}{
			"user_id":  userID.String(),
			"quest_id": questID.String(),
		})
	}

	return nil
}

// GetEnrollees gets all enrollees for a quest (admin view)
func (s *EnrollmentService) GetEnrollees(ctx context.Context, tenantID, questID uuid.UUID) ([]EnrolleeResponse, error) {
	enrollments, err := s.enrollmentRepo.FindByQuestID(ctx, tenantID, questID)
	if err != nil {
		return nil, fmt.Errorf("failed to get enrollees: %w", err)
	}

	responses := make([]EnrolleeResponse, len(enrollments))
	for i, enrollment := range enrollments {
		progressPct := 0
		if enrollment.TotalSteps > 0 {
			progressPct = (enrollment.CompletedSteps * 100) / enrollment.TotalSteps
		}
		responses[i] = EnrolleeResponse{
			UserID:         enrollment.UserID,
			Status:         string(enrollment.Status),
			CompletedSteps: enrollment.CompletedSteps,
			TotalSteps:     enrollment.TotalSteps,
			ProgressPct:    progressPct,
			StartedAt:      enrollment.StartedAt,
		}
	}

	return responses, nil
}
