package services

import (
	"context"
	"fmt"

	"quester/internal/modules/lms/models"
	"quester/internal/shared/database"
	"quester/internal/shared/events"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// EnrollmentService handles enrollment business logic
type EnrollmentService struct {
	courseRepo     CourseRepository
	enrollmentRepo EnrollmentRepository
	eventBus       *events.EventBus
	tm             database.TransactionManager
}

// NewEnrollmentService creates a new enrollment service
func NewEnrollmentService(
	courseRepo CourseRepository,
	enrollmentRepo EnrollmentRepository,
	eventBus *events.EventBus,
	tm database.TransactionManager,
) *EnrollmentService {
	return &EnrollmentService{
		courseRepo:     courseRepo,
		enrollmentRepo: enrollmentRepo,
		eventBus:       eventBus,
		tm:             tm,
	}
}

// Enroll enrolls a user in a course
func (s *EnrollmentService) Enroll(ctx context.Context, tenantID, userID, courseID uuid.UUID) (*EnrollmentResponse, error) {
	// Check course exists and is published
	course, err := s.courseRepo.FindByID(ctx, tenantID, courseID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrCourseNotFound
		}
		return nil, fmt.Errorf("failed to find course: %w", err)
	}

	if !course.IsPublished {
		return nil, models.ErrCourseNotPublished
	}

	// Check if already enrolled
	exists, err := s.enrollmentRepo.Exists(ctx, tenantID, userID, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to check enrollment: %w", err)
	}
	if exists {
		return nil, models.ErrAlreadyEnrolled
	}

	// Check prerequisites
	prereqIDs, err := s.courseRepo.GetPrerequisites(ctx, tenantID, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get prerequisites: %w", err)
	}

	if len(prereqIDs) > 0 {
		completedIDs, err := s.enrollmentRepo.FindCompletedByUser(ctx, tenantID, userID)
		if err != nil {
			return nil, fmt.Errorf("failed to get completed courses: %w", err)
		}

		completedSet := make(map[uuid.UUID]bool)
		for _, id := range completedIDs {
			completedSet[id] = true
		}

		for _, prereqID := range prereqIDs {
			if !completedSet[prereqID] {
				return nil, models.ErrPrerequisitesNotMet
			}
		}
	}

	// Check payment if course has price
	if course.Price > 0 {
		// TODO: Check payment via Marketplace module
		return nil, models.ErrPaymentRequired
	}

	// Create enrollment
	// Create enrollment
	enrollment := &models.Enrollment{
		TenantID: tenantID,
		UserID:   userID,
		CourseID: courseID,
		Status:   models.StatusEnrolled,
		Progress: 0,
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

	// Publish event
	if s.eventBus != nil {
		s.eventBus.Publish(ctx, events.EventCourseEnrolled, tenantID, map[string]interface{}{
			"user_id":   userID.String(),
			"course_id": courseID.String(),
		})
	}

	resp := ToEnrollmentResponse(enrollment)
	resp.CourseTitle = course.Title
	return &resp, nil
}

// GetMyEnrollments returns user's enrollments
func (s *EnrollmentService) GetMyEnrollments(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]EnrollmentResponse, int64, error) {
	enrollments, total, err := s.enrollmentRepo.FindByUser(ctx, tenantID, userID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get enrollments: %w", err)
	}

	responses := ToEnrollmentResponses(enrollments)

	// Enrich with course titles
	for i, e := range enrollments {
		course, _ := s.courseRepo.FindByID(ctx, tenantID, e.CourseID)
		if course != nil {
			responses[i].CourseTitle = course.Title
		}
	}

	return responses, total, nil
}

// GetEnrollment gets a specific enrollment
func (s *EnrollmentService) GetEnrollment(ctx context.Context, tenantID, userID, courseID uuid.UUID) (*EnrollmentResponse, error) {
	enrollment, err := s.enrollmentRepo.FindByUserAndCourse(ctx, tenantID, userID, courseID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrEnrollmentNotFound
		}
		return nil, fmt.Errorf("failed to get enrollment: %w", err)
	}

	resp := ToEnrollmentResponse(enrollment)
	return &resp, nil
}

// IsEnrolled checks if user is enrolled in a course
func (s *EnrollmentService) IsEnrolled(ctx context.Context, tenantID, userID, courseID uuid.UUID) (bool, error) {
	return s.enrollmentRepo.Exists(ctx, tenantID, userID, courseID)
}
