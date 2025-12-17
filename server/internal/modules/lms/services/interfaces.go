package services

import (
	"context"

	"quester/internal/modules/lms/models"

	"github.com/google/uuid"
)

// AssessmentRepository interface
type AssessmentRepository interface {
	Create(ctx context.Context, assessment *models.Assessment) error
	FindByID(ctx context.Context, tenantID, assessmentID uuid.UUID) (*models.Assessment, error)
	FindByLessonID(ctx context.Context, tenantID, lessonID uuid.UUID) (*models.Assessment, error)
	Update(ctx context.Context, tenantID uuid.UUID, assessment *models.Assessment) error
	Delete(ctx context.Context, tenantID, assessmentID uuid.UUID) error
	CreateAttempt(ctx context.Context, attempt *models.AssessmentAttempt) error
	CountAttempts(ctx context.Context, tenantID, userID, assessmentID uuid.UUID) (int64, error)
	GetAttempts(ctx context.Context, tenantID, userID, assessmentID uuid.UUID) ([]models.AssessmentAttempt, error)
	GetBestAttempt(ctx context.Context, tenantID, userID, assessmentID uuid.UUID) (*models.AssessmentAttempt, error)
	HasPassedAttempt(ctx context.Context, tenantID, userID, assessmentID uuid.UUID) (bool, error)
}

// CertificateRepository interface
type CertificateRepository interface {
	Create(ctx context.Context, certificate *models.Certificate) error
	FindByID(ctx context.Context, certificateID uuid.UUID) (*models.Certificate, error)
	FindByIDWithTenant(ctx context.Context, tenantID, certificateID uuid.UUID) (*models.Certificate, error)
	FindByUser(ctx context.Context, tenantID, userID uuid.UUID) ([]models.Certificate, error)
	FindByUserAndCourse(ctx context.Context, tenantID, userID, courseID uuid.UUID) (*models.Certificate, error)
	Exists(ctx context.Context, tenantID, userID, courseID uuid.UUID) (bool, error)
	UpdatePDF(ctx context.Context, tenantID, certificateID uuid.UUID, pdfURL string) error
}

// CourseRepository interface
type CourseRepository interface {
	Create(ctx context.Context, course *models.Course) error
	FindByID(ctx context.Context, tenantID, courseID uuid.UUID) (*models.Course, error)
	FindByIDWithLessons(ctx context.Context, tenantID, courseID uuid.UUID) (*models.Course, error)
	ListPublished(ctx context.Context, tenantID uuid.UUID, level string, page, pageSize int) ([]models.Course, int64, error)
	ListByInstructor(ctx context.Context, tenantID, instructorID uuid.UUID) ([]models.Course, error)
	Update(ctx context.Context, tenantID uuid.UUID, course *models.Course) error
	Delete(ctx context.Context, tenantID, courseID uuid.UUID) error
	Publish(ctx context.Context, tenantID, courseID uuid.UUID) error
	Unpublish(ctx context.Context, tenantID, courseID uuid.UUID) error
	GetPrerequisites(ctx context.Context, tenantID, courseID uuid.UUID) ([]uuid.UUID, error)
	AddPrerequisite(ctx context.Context, prereq *models.CoursePrerequisite) error
	RemovePrerequisite(ctx context.Context, tenantID, courseID, prereqCourseID uuid.UUID) error
}

// EnrollmentRepository interface
type EnrollmentRepository interface {
	Create(ctx context.Context, enrollment *models.Enrollment) error
	FindByID(ctx context.Context, tenantID, enrollmentID uuid.UUID) (*models.Enrollment, error)
	FindByUserAndCourse(ctx context.Context, tenantID, userID, courseID uuid.UUID) (*models.Enrollment, error)
	FindByUser(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.Enrollment, int64, error)
	FindCompletedByUser(ctx context.Context, tenantID, userID uuid.UUID) ([]uuid.UUID, error)
	UpdateProgress(ctx context.Context, tenantID, enrollmentID uuid.UUID, progress int, status models.EnrollmentStatus) error
	Exists(ctx context.Context, tenantID, userID, courseID uuid.UUID) (bool, error)
}

// LessonRepository interface
type LessonRepository interface {
	Create(ctx context.Context, lesson *models.Lesson) error
	FindByID(ctx context.Context, tenantID, lessonID uuid.UUID) (*models.Lesson, error)
	FindByCourseID(ctx context.Context, tenantID, courseID uuid.UUID) ([]models.Lesson, error)
	Update(ctx context.Context, tenantID uuid.UUID, lesson *models.Lesson) error
	Delete(ctx context.Context, tenantID, lessonID uuid.UUID) error
	CountByCourse(ctx context.Context, tenantID, courseID uuid.UUID) (int64, error)
	GetMaxOrder(ctx context.Context, tenantID, courseID uuid.UUID) (int, error)
	UpdateOrder(ctx context.Context, tenantID, lessonID uuid.UUID, order int) error
}

// ProgressRepository interface
type ProgressRepository interface {
	CreateLessonProgress(ctx context.Context, progress *models.LessonProgress) error
	FindLessonProgress(ctx context.Context, tenantID, userID, lessonID uuid.UUID) (*models.LessonProgress, error)
	FindOrCreateLessonProgress(ctx context.Context, tenantID, userID, lessonID, courseID uuid.UUID) (*models.LessonProgress, bool, error)
	MarkLessonComplete(ctx context.Context, tenantID, progressID uuid.UUID, score *int) error
	CountCompletedLessons(ctx context.Context, tenantID, userID, courseID uuid.UUID) (int64, error)
	FindOrCreateVideoProgress(ctx context.Context, tenantID, userID, lessonID uuid.UUID) (*models.VideoProgress, bool, error)
	UpdateVideoProgress(ctx context.Context, tenantID, progressID uuid.UUID, watchedPct, lastPosition int) error
	GetVideoProgress(ctx context.Context, tenantID, userID, lessonID uuid.UUID) (*models.VideoProgress, error)
}
