package services

import (
	"time"

	"quester/internal/modules/lms/models"

	"github.com/google/uuid"
)

// ========================================
// Course DTOs
// ========================================

// CourseResponse represents a course in responses
type CourseResponse struct {
	ID           uuid.UUID        `json:"id"`
	Title        string           `json:"title"`
	Description  string           `json:"description"`
	Thumbnail    string           `json:"thumbnail,omitempty"`
	Duration     int              `json:"duration"`
	Level        string           `json:"level"`
	Price        int              `json:"price"`
	Currency     string           `json:"currency"`
	IsPublished  bool             `json:"is_published"`
	InstructorID uuid.UUID        `json:"instructor_id"`
	Lessons      []LessonResponse `json:"lessons,omitempty"`
	CreatedAt    string           `json:"created_at"`
}

// CreateCourseInput represents input for creating a course
type CreateCourseInput struct {
	Title       string `json:"title" validate:"required,min=1,max=255"`
	Description string `json:"description"`
	Thumbnail   string `json:"thumbnail"`
	Duration    int    `json:"duration"`
	Level       string `json:"level" validate:"oneof=beginner intermediate advanced"`
	Price       int    `json:"price"`
	Currency    string `json:"currency"`
}

// UpdateCourseInput represents input for updating a course
type UpdateCourseInput struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Thumbnail   *string `json:"thumbnail,omitempty"`
	Duration    *int    `json:"duration,omitempty"`
	Level       *string `json:"level,omitempty"`
	Price       *int    `json:"price,omitempty"`
	Currency    *string `json:"currency,omitempty"`
}

// ========================================
// Lesson DTOs
// ========================================

// LessonResponse represents a lesson in responses
type LessonResponse struct {
	ID            uuid.UUID `json:"id"`
	CourseID      uuid.UUID `json:"course_id"`
	Title         string    `json:"title"`
	Content       string    `json:"content,omitempty"`
	ContentType   string    `json:"content_type"`
	VideoURL      string    `json:"video_url,omitempty"`
	Duration      int       `json:"duration"`
	Order         int       `json:"order"`
	IsCompleted   bool      `json:"is_completed,omitempty"`
	VideoProgress int       `json:"video_progress,omitempty"`
}

// CreateLessonInput represents input for creating a lesson
type CreateLessonInput struct {
	Title       string `json:"title" validate:"required,min=1,max=255"`
	Content     string `json:"content"`
	ContentType string `json:"content_type" validate:"oneof=text video quiz"`
	VideoURL    string `json:"video_url,omitempty"`
	Duration    int    `json:"duration"`
}

// UpdateLessonInput represents input for updating a lesson
type UpdateLessonInput struct {
	Title       *string `json:"title,omitempty"`
	Content     *string `json:"content,omitempty"`
	ContentType *string `json:"content_type,omitempty"`
	VideoURL    *string `json:"video_url,omitempty"`
	Duration    *int    `json:"duration,omitempty"`
}

// ReorderLessonsInput represents input for reordering lessons
type ReorderLessonsInput struct {
	LessonIDs []uuid.UUID `json:"lesson_ids" validate:"required"`
}

// ========================================
// Enrollment DTOs
// ========================================

// EnrollmentResponse represents an enrollment in responses
type EnrollmentResponse struct {
	ID          uuid.UUID `json:"id"`
	CourseID    uuid.UUID `json:"course_id"`
	CourseTitle string    `json:"course_title,omitempty"`
	Status      string    `json:"status"`
	Progress    int       `json:"progress"`
	EnrolledAt  string    `json:"enrolled_at"`
	CompletedAt *string   `json:"completed_at,omitempty"`
}

// ========================================
// Assessment DTOs
// ========================================

// Question represents a quiz question
type Question struct {
	ID       string   `json:"id"`
	Question string   `json:"question"`
	Type     string   `json:"type"` // multiple_choice, true_false
	Options  []string `json:"options,omitempty"`
	Answer   string   `json:"answer"` // hidden from response
}

// AssessmentResponse represents an assessment in responses
type AssessmentResponse struct {
	ID           uuid.UUID  `json:"id"`
	LessonID     uuid.UUID  `json:"lesson_id"`
	Title        string     `json:"title"`
	Questions    []Question `json:"questions"`
	PassScore    int        `json:"pass_score"`
	MaxAttempts  int        `json:"max_attempts"`
	AttemptsUsed int        `json:"attempts_used,omitempty"`
	BestScore    *int       `json:"best_score,omitempty"`
	HasPassed    bool       `json:"has_passed,omitempty"`
}

// CreateAssessmentInput represents input for creating an assessment
type CreateAssessmentInput struct {
	Title       string `json:"title" validate:"required"`
	Questions   string `json:"questions" validate:"required"` // JSON
	PassScore   int    `json:"pass_score"`
	MaxAttempts int    `json:"max_attempts"`
}

// SubmitAssessmentInput represents input for submitting assessment answers
type SubmitAssessmentInput struct {
	Answers map[string]string `json:"answers" validate:"required"` // questionID -> answer
}

// AssessmentResultResponse represents assessment submission result
type AssessmentResultResponse struct {
	Score        int  `json:"score"`
	PassScore    int  `json:"pass_score"`
	Passed       bool `json:"passed"`
	AttemptsLeft int  `json:"attempts_left"`
	XPAwarded    int  `json:"xp_awarded,omitempty"`
}

// ========================================
// Certificate DTOs
// ========================================

// CertificateResponse represents a certificate in responses
type CertificateResponse struct {
	ID          uuid.UUID `json:"id"`
	CourseID    uuid.UUID `json:"course_id"`
	CourseTitle string    `json:"course_title,omitempty"`
	IssuedAt    string    `json:"issued_at"`
	CertURL     string    `json:"cert_url"`
	CertPDF     string    `json:"cert_pdf,omitempty"`
}

// ========================================
// Video Progress DTOs
// ========================================

// UpdateVideoProgressInput represents input for updating video progress
type UpdateVideoProgressInput struct {
	WatchedPct   int `json:"watched_pct" validate:"min=0,max=100"`
	LastPosition int `json:"last_position"`
}

// ========================================
// Conversion Helpers
// ========================================

// ToCourseResponse converts model to response
func ToCourseResponse(c *models.Course) CourseResponse {
	resp := CourseResponse{
		ID:           c.ID,
		Title:        c.Title,
		Description:  c.Description,
		Thumbnail:    c.Thumbnail,
		Duration:     c.Duration,
		Level:        string(c.Level),
		Price:        c.Price,
		Currency:     c.Currency,
		IsPublished:  c.IsPublished,
		InstructorID: c.InstructorID,
		CreatedAt:    c.CreatedAt.Format(time.RFC3339),
	}
	if len(c.Lessons) > 0 {
		resp.Lessons = ToLessonResponses(c.Lessons)
	}
	return resp
}

// ToCourseResponses converts slice of models to responses
func ToCourseResponses(courses []models.Course) []CourseResponse {
	responses := make([]CourseResponse, len(courses))
	for i, c := range courses {
		responses[i] = ToCourseResponse(&c)
	}
	return responses
}

// ToLessonResponse converts model to response
func ToLessonResponse(l *models.Lesson) LessonResponse {
	return LessonResponse{
		ID:          l.ID,
		CourseID:    l.CourseID,
		Title:       l.Title,
		Content:     l.Content,
		ContentType: string(l.ContentType),
		VideoURL:    l.VideoURL,
		Duration:    l.Duration,
		Order:       l.Order,
	}
}

// ToLessonResponses converts slice of models to responses
func ToLessonResponses(lessons []models.Lesson) []LessonResponse {
	responses := make([]LessonResponse, len(lessons))
	for i, l := range lessons {
		responses[i] = ToLessonResponse(&l)
	}
	return responses
}

// ToEnrollmentResponse converts model to response
func ToEnrollmentResponse(e *models.Enrollment) EnrollmentResponse {
	resp := EnrollmentResponse{
		ID:         e.ID,
		CourseID:   e.CourseID,
		Status:     string(e.Status),
		Progress:   e.Progress,
		EnrolledAt: e.EnrolledAt.Format(time.RFC3339),
	}
	if e.CompletedAt != nil {
		completedAt := e.CompletedAt.Format(time.RFC3339)
		resp.CompletedAt = &completedAt
	}
	return resp
}

// ToEnrollmentResponses converts slice of models to responses
func ToEnrollmentResponses(enrollments []models.Enrollment) []EnrollmentResponse {
	responses := make([]EnrollmentResponse, len(enrollments))
	for i, e := range enrollments {
		responses[i] = ToEnrollmentResponse(&e)
	}
	return responses
}

// ToCertificateResponse converts model to response
func ToCertificateResponse(c *models.Certificate) CertificateResponse {
	return CertificateResponse{
		ID:       c.ID,
		CourseID: c.CourseID,
		IssuedAt: c.IssuedAt.Format(time.RFC3339),
		CertURL:  c.CertURL,
		CertPDF:  c.CertPDF,
	}
}

// ToCertificateResponses converts slice of models to responses
func ToCertificateResponses(certs []models.Certificate) []CertificateResponse {
	responses := make([]CertificateResponse, len(certs))
	for i, c := range certs {
		responses[i] = ToCertificateResponse(&c)
	}
	return responses
}
