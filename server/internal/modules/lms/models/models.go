package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Domain errors
var (
	ErrCourseNotFound      = errors.New("course not found")
	ErrLessonNotFound      = errors.New("lesson not found")
	ErrAssessmentNotFound  = errors.New("assessment not found")
	ErrCertificateNotFound = errors.New("certificate not found")
	ErrEnrollmentNotFound  = errors.New("enrollment not found")
	ErrAlreadyEnrolled     = errors.New("already enrolled")
	ErrPrerequisitesNotMet = errors.New("prerequisites not met")
	ErrMaxAttemptsReached  = errors.New("maximum attempts reached")
	ErrCourseNotPublished  = errors.New("course not published")
	ErrPaymentRequired     = errors.New("payment required")
)

// Course level
type CourseLevel string

const (
	LevelBeginner     CourseLevel = "beginner"
	LevelIntermediate CourseLevel = "intermediate"
	LevelAdvanced     CourseLevel = "advanced"
)

// Enrollment status
type EnrollmentStatus string

const (
	StatusEnrolled   EnrollmentStatus = "enrolled"
	StatusInProgress EnrollmentStatus = "in_progress"
	StatusCompleted  EnrollmentStatus = "completed"
)

// Content type
type ContentType string

const (
	ContentText  ContentType = "text"
	ContentVideo ContentType = "video"
	ContentQuiz  ContentType = "quiz"
)

// Course represents a learning course
type Course struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Title        string         `gorm:"type:varchar(255);not null" json:"title"`
	Description  string         `gorm:"type:text" json:"description"`
	Thumbnail    string         `gorm:"type:varchar(500)" json:"thumbnail"`
	Duration     int            `gorm:"default:0" json:"duration"` // in minutes
	Level        CourseLevel    `gorm:"type:varchar(20);default:'beginner'" json:"level"`
	Price        int            `gorm:"default:0" json:"price"` // in cents
	Currency     string         `gorm:"type:varchar(3);default:'INR'" json:"currency"`
	IsPublished  bool           `gorm:"default:false" json:"is_published"`
	InstructorID uuid.UUID      `gorm:"type:uuid" json:"instructor_id"`
	CreatedAt    time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Lessons       []Lesson             `gorm:"foreignKey:CourseID" json:"lessons,omitempty"`
	Prerequisites []CoursePrerequisite `gorm:"foreignKey:CourseID" json:"prerequisites,omitempty"`
}

// Lesson represents a lesson within a course
type Lesson struct {
	ID          uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID   `gorm:"type:uuid;not null;index" json:"tenant_id"`
	CourseID    uuid.UUID   `gorm:"type:uuid;not null;index" json:"course_id"`
	Title       string      `gorm:"type:varchar(255);not null" json:"title"`
	Content     string      `gorm:"type:text" json:"content"`
	ContentType ContentType `gorm:"type:varchar(20);default:'text'" json:"content_type"`
	VideoURL    string      `gorm:"type:varchar(500)" json:"video_url,omitempty"`
	Duration    int         `gorm:"default:0" json:"duration"`
	Order       int         `gorm:"default:0" json:"order"`
	CreatedAt   time.Time   `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time   `gorm:"autoUpdateTime" json:"updated_at"`
}

// Assessment represents a quiz or test
type Assessment struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	LessonID    uuid.UUID `gorm:"type:uuid;not null;index" json:"lesson_id"`
	Title       string    `gorm:"type:varchar(255);not null" json:"title"`
	Questions   string    `gorm:"type:jsonb" json:"questions"` // JSON array of questions
	PassScore   int       `gorm:"default:70" json:"pass_score"`
	MaxAttempts int       `gorm:"default:3" json:"max_attempts"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// Certificate represents a course completion certificate
type Certificate struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID   uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	CourseID uuid.UUID `gorm:"type:uuid;not null;index" json:"course_id"`
	IssuedAt time.Time `gorm:"autoCreateTime" json:"issued_at"`
	CertURL  string    `gorm:"type:varchar(500)" json:"cert_url"`
	CertPDF  string    `gorm:"type:varchar(500)" json:"cert_pdf,omitempty"`
}

// Enrollment represents user enrollment in a course
type Enrollment struct {
	ID          uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID        `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID      uuid.UUID        `gorm:"type:uuid;not null;index:idx_enrollment_user_course" json:"user_id"`
	CourseID    uuid.UUID        `gorm:"type:uuid;not null;index:idx_enrollment_user_course" json:"course_id"`
	Status      EnrollmentStatus `gorm:"type:varchar(20);default:'enrolled'" json:"status"`
	Progress    int              `gorm:"default:0" json:"progress"` // 0-100
	EnrolledAt  time.Time        `gorm:"autoCreateTime" json:"enrolled_at"`
	CompletedAt *time.Time       `json:"completed_at,omitempty"`
}

// LessonProgress tracks user progress on a lesson
type LessonProgress struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID      uuid.UUID  `gorm:"type:uuid;not null;index:idx_lesson_progress_user" json:"user_id"`
	LessonID    uuid.UUID  `gorm:"type:uuid;not null;index:idx_lesson_progress_user" json:"lesson_id"`
	CourseID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"course_id"`
	IsCompleted bool       `gorm:"default:false" json:"is_completed"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	Score       *int       `json:"score,omitempty"` // for quiz lessons
}

// CoursePrerequisite defines prerequisite courses
type CoursePrerequisite struct {
	ID                   uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID             uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	CourseID             uuid.UUID `gorm:"type:uuid;not null;index" json:"course_id"`
	PrerequisiteCourseID uuid.UUID `gorm:"type:uuid;not null" json:"prerequisite_course_id"`
}

// AssessmentAttempt tracks assessment attempts
type AssessmentAttempt struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;index:idx_attempt_user" json:"user_id"`
	AssessmentID uuid.UUID `gorm:"type:uuid;not null;index:idx_attempt_user" json:"assessment_id"`
	Answers      string    `gorm:"type:jsonb" json:"answers"`
	Score        int       `gorm:"default:0" json:"score"`
	Passed       bool      `gorm:"default:false" json:"passed"`
	AttemptedAt  time.Time `gorm:"autoCreateTime" json:"attempted_at"`
}

// VideoProgress tracks video watch progress
type VideoProgress struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;index:idx_video_progress_user" json:"user_id"`
	LessonID     uuid.UUID `gorm:"type:uuid;not null;index:idx_video_progress_user" json:"lesson_id"`
	WatchedPct   int       `gorm:"default:0" json:"watched_pct"`   // 0-100
	LastPosition int       `gorm:"default:0" json:"last_position"` // seconds
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName sets custom table names
func (Course) TableName() string             { return "courses" }
func (Lesson) TableName() string             { return "lessons" }
func (Assessment) TableName() string         { return "assessments" }
func (Certificate) TableName() string        { return "certificates" }
func (Enrollment) TableName() string         { return "enrollments" }
func (LessonProgress) TableName() string     { return "lesson_progress" }
func (CoursePrerequisite) TableName() string { return "course_prerequisites" }
func (AssessmentAttempt) TableName() string  { return "assessment_attempts" }
func (VideoProgress) TableName() string      { return "video_progress" }
