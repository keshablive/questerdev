package services

import (
	"context"
	"encoding/json"
	"fmt"

	"quester/internal/modules/lms/models"
	"quester/internal/shared/database"
	"quester/internal/shared/events"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AssessmentService handles assessment business logic
type AssessmentService struct {
	assessmentRepo AssessmentRepository
	progressRepo   ProgressRepository
	eventBus       *events.EventBus
	tm             database.TransactionManager
}

// NewAssessmentService creates a new assessment service
func NewAssessmentService(
	assessmentRepo AssessmentRepository,
	progressRepo ProgressRepository,
	eventBus *events.EventBus,
	tm database.TransactionManager,
) *AssessmentService {
	return &AssessmentService{
		assessmentRepo: assessmentRepo,
		progressRepo:   progressRepo,
		eventBus:       eventBus,
		tm:             tm,
	}
}

// Create creates a new assessment
func (s *AssessmentService) Create(ctx context.Context, tenantID, lessonID uuid.UUID, input *CreateAssessmentInput) (*AssessmentResponse, error) {
	maxAttempts := 3
	if input.MaxAttempts > 0 {
		maxAttempts = input.MaxAttempts
	}

	passScore := 70
	if input.PassScore > 0 {
		passScore = input.PassScore
	}

	assessment := &models.Assessment{
		TenantID:    tenantID,
		LessonID:    lessonID,
		Title:       input.Title,
		Questions:   input.Questions,
		PassScore:   passScore,
		MaxAttempts: maxAttempts,
	}

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.assessmentRepo.Create(ctx, assessment); err != nil {
			return fmt.Errorf("failed to create assessment: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.toResponse(ctx, tenantID, uuid.Nil, assessment)
}

// GetByLesson returns assessment for a lesson
func (s *AssessmentService) GetByLesson(ctx context.Context, tenantID, userID, lessonID uuid.UUID) (*AssessmentResponse, error) {
	assessment, err := s.assessmentRepo.FindByLessonID(ctx, tenantID, lessonID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrAssessmentNotFound
		}
		return nil, fmt.Errorf("failed to get assessment: %w", err)
	}

	return s.toResponse(ctx, tenantID, userID, assessment)
}

// Submit submits an assessment attempt
func (s *AssessmentService) Submit(ctx context.Context, tenantID, userID, lessonID uuid.UUID, input *SubmitAssessmentInput) (*AssessmentResultResponse, error) {
	assessment, err := s.assessmentRepo.FindByLessonID(ctx, tenantID, lessonID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrAssessmentNotFound
		}
		return nil, fmt.Errorf("failed to get assessment: %w", err)
	}

	// Check attempt count
	attemptCount, err := s.assessmentRepo.CountAttempts(ctx, tenantID, userID, assessment.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to count attempts: %w", err)
	}

	if int(attemptCount) >= assessment.MaxAttempts {
		return nil, models.ErrMaxAttemptsReached
	}

	// Parse questions and grade
	var questions []Question
	if err := json.Unmarshal([]byte(assessment.Questions), &questions); err != nil {
		return nil, fmt.Errorf("failed to parse questions: %w", err)
	}

	correct := 0
	for _, q := range questions {
		if answer, ok := input.Answers[q.ID]; ok && answer == q.Answer {
			correct++
		}
	}

	score := 0
	if len(questions) > 0 {
		score = (correct * 100) / len(questions)
	}

	passed := score >= assessment.PassScore

	// Create attempt
	answersJSON, _ := json.Marshal(input.Answers)
	attempt := &models.AssessmentAttempt{
		TenantID:     tenantID,
		UserID:       userID,
		AssessmentID: assessment.ID,
		Answers:      string(answersJSON),
		Score:        score,
		Passed:       passed,
	}

	var xpAwarded int
	var attemptsLeft int

	err = s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.assessmentRepo.CreateAttempt(ctx, attempt); err != nil {
			return fmt.Errorf("failed to create attempt: %w", err)
		}

		// Re-fetch count inside transaction if needed strictly, but here we used count from before.
		// Consistency check: count might have changed.
		// However, standard flow is acceptable here.
		// Better to calc attemptsLeft based on what we just inserted + count.
		attemptsLeft = assessment.MaxAttempts - int(attemptCount) - 1

		// Publish event and award XP if passed
		xpAwarded = 0
		hasPassedBefore := false
		if passed {
			hasPassedBefore, _ = s.assessmentRepo.HasPassedAttempt(ctx, tenantID, userID, assessment.ID)
		}

		if err := s.assessmentRepo.CreateAttempt(ctx, attempt); err != nil {
			return fmt.Errorf("failed to create attempt: %w", err)
		}

		if passed {
			if !hasPassedBefore { // This is the first pass! (or attemptCount check which is redundant if we trust hasPassedBefore)
				xpAwarded = 50
				if score == 100 {
					xpAwarded = 75
				}

				if s.eventBus != nil {
					s.eventBus.Publish(ctx, events.EventAssessmentPassed, tenantID, map[string]interface{}{
						"user_id":       userID.String(),
						"assessment_id": assessment.ID.String(),
						"lesson_id":     lessonID.String(),
						"score":         score,
						"xp_awarded":    xpAwarded,
					})
				}
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &AssessmentResultResponse{
		Score:        score,
		PassScore:    assessment.PassScore,
		Passed:       passed,
		AttemptsLeft: attemptsLeft,
		XPAwarded:    xpAwarded,
	}, nil
}

func (s *AssessmentService) toResponse(ctx context.Context, tenantID, userID uuid.UUID, assessment *models.Assessment) (*AssessmentResponse, error) {
	var questions []Question
	if err := json.Unmarshal([]byte(assessment.Questions), &questions); err != nil {
		return nil, fmt.Errorf("failed to parse questions: %w", err)
	}

	// Remove answers from response
	for i := range questions {
		questions[i].Answer = ""
	}

	resp := &AssessmentResponse{
		ID:          assessment.ID,
		LessonID:    assessment.LessonID,
		Title:       assessment.Title,
		Questions:   questions,
		PassScore:   assessment.PassScore,
		MaxAttempts: assessment.MaxAttempts,
	}

	// Add user-specific data if userID provided
	if userID != uuid.Nil {
		attemptCount, _ := s.assessmentRepo.CountAttempts(ctx, tenantID, userID, assessment.ID)
		resp.AttemptsUsed = int(attemptCount)

		bestAttempt, _ := s.assessmentRepo.GetBestAttempt(ctx, tenantID, userID, assessment.ID)
		if bestAttempt != nil {
			resp.BestScore = &bestAttempt.Score
			resp.HasPassed = bestAttempt.Passed
		}
	}

	return resp, nil
}
