package services

import (
	"time"

	"quester/internal/modules/quest/models"

	"github.com/google/uuid"
)

// CreateQuestInput represents input for creating a quest
type CreateQuestInput struct {
	Title        string `json:"title" validate:"required,min=1,max=255"`
	Description  string `json:"description"`
	ImageURL     string `json:"image_url" validate:"omitempty,url"`
	Type         string `json:"type" validate:"omitempty,oneof=standard boss daily"`
	Difficulty   int    `json:"difficulty" validate:"min=1,max=10"`
	XPReward     int    `json:"xp_reward" validate:"min=0"`
	CoinReward   int    `json:"coin_reward" validate:"min=0"`
	IsSequential *bool  `json:"is_sequential"`
	MaxEnrollees *int   `json:"max_enrollees" validate:"omitempty,min=1"`
	TimeLimit    *int   `json:"time_limit" validate:"omitempty,min=1"`
}

// UpdateQuestInput represents input for updating a quest
type UpdateQuestInput struct {
	Title        *string `json:"title" validate:"omitempty,min=1,max=255"`
	Description  *string `json:"description"`
	ImageURL     *string `json:"image_url" validate:"omitempty,url"`
	Type         *string `json:"type" validate:"omitempty,oneof=standard boss daily"`
	Difficulty   *int    `json:"difficulty" validate:"omitempty,min=1,max=10"`
	XPReward     *int    `json:"xp_reward" validate:"omitempty,min=0"`
	CoinReward   *int    `json:"coin_reward" validate:"omitempty,min=0"`
	IsSequential *bool   `json:"is_sequential"`
	MaxEnrollees *int    `json:"max_enrollees" validate:"omitempty,min=1"`
	TimeLimit    *int    `json:"time_limit" validate:"omitempty,min=1"`
	IsActive     *bool   `json:"is_active"`
}

// QuestResponse represents a quest in API responses
type QuestResponse struct {
	ID            uuid.UUID      `json:"id"`
	Title         string         `json:"title"`
	Description   string         `json:"description"`
	ImageURL      string         `json:"image_url"`
	Type          string         `json:"type"`
	Difficulty    int            `json:"difficulty"`
	XPReward      int            `json:"xp_reward"`
	CoinReward    int            `json:"coin_reward"`
	IsActive      bool           `json:"is_active"`
	IsPublished   bool           `json:"is_published"`
	IsSequential  bool           `json:"is_sequential"`
	MaxEnrollees  *int           `json:"max_enrollees,omitempty"`
	EnrolleeCount int            `json:"enrollee_count"`
	SpotsLeft     *int           `json:"spots_left,omitempty"`
	StepCount     int            `json:"step_count"`
	Steps         []StepResponse `json:"steps,omitempty"`
	CreatedBy     uuid.UUID      `json:"created_by"`
	CreatedAt     time.Time      `json:"created_at"`
}

// CreateStepInput represents input for creating a step
type CreateStepInput struct {
	Title       string `json:"title" validate:"required,min=1,max=255"`
	Description string `json:"description"`
	Order       *int   `json:"order"`
	XPReward    int    `json:"xp_reward" validate:"min=0"`
	StepType    string `json:"step_type" validate:"required,oneof=action quiz video document"`
	ContentURL  string `json:"content_url" validate:"omitempty,url"`
	ContentData string `json:"content_data"`
}

// UpdateStepInput represents input for updating a step
type UpdateStepInput struct {
	Title       *string `json:"title" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description"`
	XPReward    *int    `json:"xp_reward" validate:"omitempty,min=0"`
	StepType    *string `json:"step_type" validate:"omitempty,oneof=action quiz video document"`
	ContentURL  *string `json:"content_url" validate:"omitempty,url"`
	ContentData *string `json:"content_data"`
}

// ReorderStepsInput represents input for reordering steps
type ReorderStepsInput struct {
	StepIDs []uuid.UUID `json:"step_ids" validate:"required,min=1"`
}

// StepResponse represents a step in API responses
type StepResponse struct {
	ID          uuid.UUID `json:"id"`
	QuestID     uuid.UUID `json:"quest_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Order       int       `json:"order"`
	XPReward    int       `json:"xp_reward"`
	StepType    string    `json:"step_type"`
	ContentURL  string    `json:"content_url,omitempty"`
	ContentData string    `json:"content_data,omitempty"`
	IsCompleted bool      `json:"is_completed,omitempty"` // User context
	IsLocked    bool      `json:"is_locked,omitempty"`    // If sequential & prev not done
}

// EnrollmentResponse represents an enrollment in API responses
type EnrollmentResponse struct {
	ID             uuid.UUID      `json:"id"`
	QuestID        uuid.UUID      `json:"quest_id"`
	Quest          *QuestResponse `json:"quest,omitempty"`
	Status         string         `json:"status"`
	CurrentStep    int            `json:"current_step"`
	CompletedSteps int            `json:"completed_steps"`
	TotalSteps     int            `json:"total_steps"`
	ProgressPct    int            `json:"progress_percent"`
	StartedAt      time.Time      `json:"started_at"`
	FinishedAt     *time.Time     `json:"finished_at,omitempty"`
}

// EnrolleeResponse represents an enrollee in a quest
type EnrolleeResponse struct {
	UserID         uuid.UUID `json:"user_id"`
	Status         string    `json:"status"`
	CompletedSteps int       `json:"completed_steps"`
	TotalSteps     int       `json:"total_steps"`
	ProgressPct    int       `json:"progress_percent"`
	StartedAt      time.Time `json:"started_at"`
}

// ProgressResponse represents progress on a quest
type ProgressResponse struct {
	QuestID        uuid.UUID              `json:"quest_id"`
	Status         string                 `json:"status"`
	CurrentStep    int                    `json:"current_step"`
	CompletedSteps int                    `json:"completed_steps"`
	TotalSteps     int                    `json:"total_steps"`
	ProgressPct    int                    `json:"progress_percent"`
	Steps          []StepProgressResponse `json:"steps"`
}

// StepProgressResponse represents progress on a single step
type StepProgressResponse struct {
	StepID      uuid.UUID  `json:"step_id"`
	Title       string     `json:"title"`
	Order       int        `json:"order"`
	IsCompleted bool       `json:"is_completed"`
	IsLocked    bool       `json:"is_locked"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// CompleteStepResponse represents the result of completing a step
type CompleteStepResponse struct {
	StepID        uuid.UUID `json:"step_id"`
	StepTitle     string    `json:"step_title"`
	XPEarned      int       `json:"xp_earned"`
	QuestComplete bool      `json:"quest_complete"`
	TotalXP       int       `json:"total_xp,omitempty"`     // If quest complete
	CoinsEarned   int       `json:"coins_earned,omitempty"` // If quest complete
}

// ListQuestsParams represents query parameters for listing quests
type ListQuestsParams struct {
	Page     int    `query:"page"`
	PageSize int    `query:"page_size"`
	Type     string `query:"type"`
}

// Conversion helpers

// ToQuestResponse converts a Quest model to QuestResponse
func ToQuestResponse(quest *models.Quest, enrolleeCount int) *QuestResponse {
	resp := &QuestResponse{
		ID:            quest.ID,
		Title:         quest.Title,
		Description:   quest.Description,
		ImageURL:      quest.ImageURL,
		Type:          string(quest.Type),
		Difficulty:    quest.Difficulty,
		XPReward:      quest.XPReward,
		CoinReward:    quest.CoinReward,
		IsActive:      quest.IsActive,
		IsPublished:   quest.IsPublished,
		IsSequential:  quest.IsSequential,
		MaxEnrollees:  quest.MaxEnrollees,
		EnrolleeCount: enrolleeCount,
		StepCount:     len(quest.Steps),
		CreatedBy:     quest.CreatedBy,
		CreatedAt:     quest.CreatedAt,
	}

	// Calculate spots left
	if quest.MaxEnrollees != nil {
		spotsLeft := *quest.MaxEnrollees - enrolleeCount
		if spotsLeft < 0 {
			spotsLeft = 0
		}
		resp.SpotsLeft = &spotsLeft
	}

	// Convert steps
	if len(quest.Steps) > 0 {
		resp.Steps = make([]StepResponse, len(quest.Steps))
		for i, step := range quest.Steps {
			resp.Steps[i] = *ToStepResponse(&step)
		}
	}

	return resp
}

// ToStepResponse converts a Step model to StepResponse
func ToStepResponse(step *models.Step) *StepResponse {
	return &StepResponse{
		ID:          step.ID,
		QuestID:     step.QuestID,
		Title:       step.Title,
		Description: step.Description,
		Order:       step.Order,
		XPReward:    step.XPReward,
		StepType:    string(step.StepType),
		ContentURL:  step.ContentURL,
		ContentData: step.ContentData,
	}
}

// ToEnrollmentResponse converts an Enrollment model to EnrollmentResponse
func ToEnrollmentResponse(enrollment *models.Enrollment) *EnrollmentResponse {
	progressPct := 0
	if enrollment.TotalSteps > 0 {
		progressPct = (enrollment.CompletedSteps * 100) / enrollment.TotalSteps
	}

	resp := &EnrollmentResponse{
		ID:             enrollment.ID,
		QuestID:        enrollment.QuestID,
		Status:         string(enrollment.Status),
		CurrentStep:    enrollment.CurrentStep,
		CompletedSteps: enrollment.CompletedSteps,
		TotalSteps:     enrollment.TotalSteps,
		ProgressPct:    progressPct,
		StartedAt:      enrollment.StartedAt,
		FinishedAt:     enrollment.FinishedAt,
	}

	if enrollment.Quest != nil {
		resp.Quest = ToQuestResponse(enrollment.Quest, 0)
	}

	return resp
}
