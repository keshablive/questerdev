package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// QuestType represents the type of quest
type QuestType string

const (
	QuestTypeStandard QuestType = "standard"
	QuestTypeBoss     QuestType = "boss"
	QuestTypeDaily    QuestType = "daily"
)

// StepType represents the type of step
type StepType string

const (
	StepTypeAction   StepType = "action"
	StepTypeQuiz     StepType = "quiz"
	StepTypeVideo    StepType = "video"
	StepTypeDocument StepType = "document"
)

// EnrollmentStatus represents the status of an enrollment
type EnrollmentStatus string

const (
	EnrollmentStatusInProgress EnrollmentStatus = "in_progress"
	EnrollmentStatusCompleted  EnrollmentStatus = "completed"
	EnrollmentStatusAbandoned  EnrollmentStatus = "abandoned"
)

// Quest represents a quest container
type Quest struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Title        string         `gorm:"type:varchar(255);not null" json:"title"`
	Description  string         `gorm:"type:text" json:"description"`
	ImageURL     string         `gorm:"type:varchar(500)" json:"image_url"`
	Type         QuestType      `gorm:"type:varchar(20);default:'standard'" json:"type"`
	Difficulty   int            `gorm:"default:1" json:"difficulty"`
	XPReward     int            `gorm:"default:0" json:"xp_reward"`
	CoinReward   int            `gorm:"default:0" json:"coin_reward"`
	IsActive     bool           `gorm:"default:true" json:"is_active"`
	IsPublished  bool           `gorm:"default:false" json:"is_published"`
	IsSequential bool           `gorm:"default:true" json:"is_sequential"`
	MaxEnrollees *int           `json:"max_enrollees,omitempty"`
	TimeLimit    *int           `json:"time_limit,omitempty"` // minutes
	CreatedBy    uuid.UUID      `gorm:"type:uuid" json:"created_by"`
	CreatedAt    time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Steps []Step `gorm:"foreignKey:QuestID" json:"steps,omitempty"`
}

// Step represents a single step within a quest
type Step struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	QuestID     uuid.UUID      `gorm:"type:uuid;not null;index" json:"quest_id"`
	Title       string         `gorm:"type:varchar(255);not null" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	Order       int            `gorm:"default:0" json:"order"`
	XPReward    int            `gorm:"default:0" json:"xp_reward"`
	StepType    StepType       `gorm:"type:varchar(50);default:'action'" json:"step_type"`
	ContentURL  string         `gorm:"type:varchar(500)" json:"content_url,omitempty"`
	ContentData string         `gorm:"type:jsonb" json:"content_data,omitempty"` // JSON for quiz questions
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// Enrollment represents a user's enrollment in a quest
type Enrollment struct {
	ID             uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID        `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID         uuid.UUID        `gorm:"type:uuid;not null;index" json:"user_id"`
	QuestID        uuid.UUID        `gorm:"type:uuid;not null;index" json:"quest_id"`
	Status         EnrollmentStatus `gorm:"type:varchar(20);default:'in_progress'" json:"status"`
	CurrentStep    int              `gorm:"default:0" json:"current_step"`
	CompletedSteps int              `gorm:"default:0" json:"completed_steps"`
	TotalSteps     int              `gorm:"default:0" json:"total_steps"`
	StartedAt      time.Time        `gorm:"autoCreateTime" json:"started_at"`
	FinishedAt     *time.Time       `json:"finished_at,omitempty"`

	// Relationships
	Quest *Quest `gorm:"foreignKey:QuestID" json:"quest,omitempty"`
}

// Progress represents a user's progress on a quest step
type Progress struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	StepID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"step_id"`
	QuestID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"quest_id"` // For easier querying
	IsCompleted bool       `gorm:"default:false" json:"is_completed"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"created_at"`

	// Relationships
	Step *Step `gorm:"foreignKey:StepID" json:"step,omitempty"`
}

// TableName sets custom table names
func (Quest) TableName() string      { return "quests" }
func (Step) TableName() string       { return "quest_steps" }
func (Enrollment) TableName() string { return "quest_enrollments" }
func (Progress) TableName() string   { return "quest_progress" }

// Domain errors
var (
	ErrQuestNotFound        = &DomainError{Code: "QUEST_NOT_FOUND", Message: "Quest not found"}
	ErrQuestNotPublished    = &DomainError{Code: "QUEST_NOT_PUBLISHED", Message: "Quest is not available"}
	ErrQuestFull            = &DomainError{Code: "QUEST_FULL", Message: "Quest has reached maximum enrollees"}
	ErrAlreadyEnrolled      = &DomainError{Code: "ALREADY_ENROLLED", Message: "Already enrolled in this quest"}
	ErrNotEnrolled          = &DomainError{Code: "NOT_ENROLLED", Message: "Not enrolled in this quest"}
	ErrStepNotFound         = &DomainError{Code: "STEP_NOT_FOUND", Message: "Step not found"}
	ErrStepAlreadyComplete  = &DomainError{Code: "STEP_ALREADY_COMPLETE", Message: "Step already completed"}
	ErrPreviousStepRequired = &DomainError{Code: "PREVIOUS_STEP_REQUIRED", Message: "Complete the previous step first"}
	ErrQuestAlreadyComplete = &DomainError{Code: "QUEST_ALREADY_COMPLETE", Message: "Quest already completed"}
	ErrNoStepsToPublish     = &DomainError{Code: "NO_STEPS", Message: "Add at least one step before publishing"}
)

// DomainError represents a domain-specific error
type DomainError struct {
	Code    string
	Message string
}

func (e *DomainError) Error() string {
	return e.Message
}
