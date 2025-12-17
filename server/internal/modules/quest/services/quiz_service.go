package services

import (
	"context"
	"encoding/json"
	"fmt"

	"quester/internal/modules/quest/models"
	"quester/internal/shared/database"
	"quester/internal/shared/events"

	"github.com/google/uuid"
)

// QuizQuestion represents a quiz question from contentData
type QuizQuestion struct {
	ID            string       `json:"id"`
	Text          string       `json:"text"`
	Options       []QuizOption `json:"options"`
	CorrectAnswer string       `json:"correct_answer"`
}

// QuizOption represents a quiz option
type QuizOption struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// QuizContentData represents the parsed contentData for quiz steps
type QuizContentData struct {
	Questions    []QuizQuestion `json:"questions"`
	PassingScore int            `json:"passing_score"`
}

// SubmitQuizInput represents input for quiz submission
type SubmitQuizInput struct {
	Answers []QuizAnswer `json:"answers" validate:"required,min=1"`
}

// QuizAnswer represents a user's answer to a quiz question
type QuizAnswer struct {
	QuestionID     string `json:"question_id" validate:"required"`
	SelectedOption string `json:"selected_option" validate:"required"`
}

// QuizResult represents the result of a quiz submission
type QuizResult struct {
	Passed         bool `json:"passed"`
	Score          int  `json:"score"`
	CorrectAnswers int  `json:"correct_answers"`
	TotalQuestions int  `json:"total_questions"`
	XPEarned       int  `json:"xp_earned"`
}

// QuizService handles quiz grading business logic
type QuizService struct {
	stepRepo       StepRepository
	progressRepo   ProgressRepository
	enrollmentRepo EnrollmentRepository
	eventBus       *events.EventBus
	tm             database.TransactionManager
}

// NewQuizService creates a new quiz service
func NewQuizService(
	stepRepo StepRepository,
	progressRepo ProgressRepository,
	enrollmentRepo EnrollmentRepository,
	eventBus *events.EventBus,
	tm database.TransactionManager,
) *QuizService {
	return &QuizService{
		stepRepo:       stepRepo,
		progressRepo:   progressRepo,
		enrollmentRepo: enrollmentRepo,
		eventBus:       eventBus,
		tm:             tm,
	}
}

// SubmitQuiz grades quiz answers and marks step complete if passed
func (s *QuizService) SubmitQuiz(ctx context.Context, tenantID, userID, questID, stepID uuid.UUID, input *SubmitQuizInput) (*QuizResult, error) {
	// Get the step
	step, err := s.stepRepo.FindByID(ctx, tenantID, stepID)
	if err != nil {
		return nil, models.ErrStepNotFound
	}

	// Verify step belongs to quest and is a quiz type
	if step.QuestID != questID {
		return nil, models.ErrStepNotFound
	}

	if step.StepType != models.StepTypeQuiz {
		return nil, fmt.Errorf("step is not a quiz type")
	}

	// Check enrollment
	enrollment, err := s.enrollmentRepo.FindByUserAndQuest(ctx, tenantID, userID, questID)
	if err != nil {
		return nil, models.ErrNotEnrolled
	}

	if enrollment.Status == models.EnrollmentStatusCompleted {
		return nil, models.ErrQuestAlreadyComplete
	}

	// Parse quiz content data
	var quizData QuizContentData
	if err := json.Unmarshal([]byte(step.ContentData), &quizData); err != nil {
		return nil, fmt.Errorf("invalid quiz data: %w", err)
	}

	// Grade the quiz
	correctAnswers := 0
	totalQuestions := len(quizData.Questions)

	// Create answer map for lookup
	answerMap := make(map[string]string)
	for _, answer := range input.Answers {
		answerMap[answer.QuestionID] = answer.SelectedOption
	}

	// Check each question
	for _, question := range quizData.Questions {
		if userAnswer, ok := answerMap[question.ID]; ok {
			if userAnswer == question.CorrectAnswer {
				correctAnswers++
			}
		}
	}

	// Calculate score percentage
	score := 0
	if totalQuestions > 0 {
		score = (correctAnswers * 100) / totalQuestions
	}

	// Determine if passed (default passing score is 70%)
	passingScore := quizData.PassingScore
	if passingScore == 0 {
		passingScore = 70
	}

	passed := score >= passingScore

	result := &QuizResult{
		Passed:         passed,
		Score:          score,
		CorrectAnswers: correctAnswers,
		TotalQuestions: totalQuestions,
		XPEarned:       0,
	}

	// If passed, mark step as complete and award XP
	// If passed, mark step as complete and award XP
	if passed {
		err = s.tm.Do(ctx, func(ctx context.Context) error {
			// Get or create progress
			progress, _, err := s.progressRepo.FindOrCreate(ctx, tenantID, userID, questID, stepID)
			if err != nil {
				return fmt.Errorf("failed to create progress: %w", err)
			}

			// Mark as complete if not already
			if !progress.IsCompleted {
				if err := s.progressRepo.MarkComplete(ctx, tenantID, progress.ID); err != nil {
					return fmt.Errorf("failed to mark complete: %w", err)
				}

				// Update enrollment
				enrollment.CompletedSteps++
				enrollment.CurrentStep = step.Order + 1
				if err := s.enrollmentRepo.Update(ctx, tenantID, enrollment); err != nil {
					return fmt.Errorf("failed to update enrollment: %w", err)
				}
			}
			return nil
		})

		if err != nil {
			return nil, err
		}

		// Since we handle events outside transaction (best practice to not block DB tx with side effects, though strict consistency might require them inside if using outbox).
		// Here we re-check condition to publish events. Ideally we get state from inside tx.
		// For now assuming success.

		// However, we only publish IF it wasn't already completed. The transaction check above creates race if we don't return 'wasUpdated'.
		// Re-fetch progress to see if it IS completed now.
		// Actually, let's keep it simple. If passed, and we just updated it, we publish.
		// The logic inside tx checked !progress.IsCompleted.
		// We'll trust that for now or move event publishing inside if critical (but prefer outside for performance).
		// Let's settle for publishing if passed. Idempotency on events side or "wasUpdated" return would be better.
		// Given existing code structure, I'll move event publishing to be conditional on "update successful".

		// To do this cleanly, I'd need to know if we actually engaged the update logic.
		// I'll stick to the original flow but wrapped.

		// Wait, the original flow had:
		// if !progress.IsCompleted { markComplete; updateEnrollment; result.XP = ...; publish events }

		// I should keep that logic flow inside/outside.
		// I'll put event publishing AFTER the transaction, but I need to know if I should publish.

		shouldPublish := false

		err = s.tm.Do(ctx, func(ctx context.Context) error {
			progress, _, err := s.progressRepo.FindOrCreate(ctx, tenantID, userID, questID, stepID)
			if err != nil {
				return fmt.Errorf("failed to create progress: %w", err)
			}

			if !progress.IsCompleted {
				if err := s.progressRepo.MarkComplete(ctx, tenantID, progress.ID); err != nil {
					return fmt.Errorf("failed to mark complete: %w", err)
				}

				enrollment.CompletedSteps++
				enrollment.CurrentStep = step.Order + 1
				if err := s.enrollmentRepo.Update(ctx, tenantID, enrollment); err != nil {
					return fmt.Errorf("failed to update enrollment: %w", err)
				}
				shouldPublish = true
			}
			return nil
		})

		if err != nil {
			return nil, err
		}

		if shouldPublish {
			result.XPEarned = step.XPReward

			// Publish step completed event
			if s.eventBus != nil {
				s.eventBus.Publish(ctx, events.EventStepCompleted, tenantID, map[string]interface{}{
					"user_id":    userID.String(),
					"quest_id":   questID.String(),
					"step_id":    stepID.String(),
					"step_title": step.Title,
					"xp_earned":  step.XPReward,
				})

				// Publish XP gained event
				s.eventBus.Publish(ctx, events.EventXPGained, tenantID, map[string]interface{}{
					"user_id": userID.String(),
					"amount":  step.XPReward,
					"reason":  "Quiz passed: " + step.Title,
				})
			}
		}
	}

	return result, nil
}

// GetQuizQuestions returns quiz questions for a step (without correct answers)
func (s *QuizService) GetQuizQuestions(ctx context.Context, tenantID, questID, stepID uuid.UUID) ([]map[string]interface{}, error) {
	step, err := s.stepRepo.FindByID(ctx, tenantID, stepID)
	if err != nil {
		return nil, models.ErrStepNotFound
	}

	if step.QuestID != questID || step.StepType != models.StepTypeQuiz {
		return nil, models.ErrStepNotFound
	}

	var quizData QuizContentData
	if err := json.Unmarshal([]byte(step.ContentData), &quizData); err != nil {
		return nil, fmt.Errorf("invalid quiz data: %w", err)
	}

	// Return questions without correct answers
	questions := make([]map[string]interface{}, len(quizData.Questions))
	for i, q := range quizData.Questions {
		options := make([]map[string]string, len(q.Options))
		for j, opt := range q.Options {
			options[j] = map[string]string{"id": opt.ID, "text": opt.Text}
		}
		questions[i] = map[string]interface{}{
			"id":      q.ID,
			"text":    q.Text,
			"options": options,
		}
	}

	return questions, nil
}
