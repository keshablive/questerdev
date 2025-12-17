package services

import (
	"context"
	"fmt"

	"quester/internal/modules/lms/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CourseService handles course business logic
type CourseService struct {
	courseRepo     CourseRepository
	enrollmentRepo EnrollmentRepository
	tm             database.TransactionManager
}

// NewCourseService creates a new course service
func NewCourseService(
	courseRepo CourseRepository,
	enrollmentRepo EnrollmentRepository,
	tm database.TransactionManager,
) *CourseService {
	return &CourseService{
		courseRepo:     courseRepo,
		enrollmentRepo: enrollmentRepo,
		tm:             tm,
	}
}

// Create creates a new course
func (s *CourseService) Create(ctx context.Context, tenantID, instructorID uuid.UUID, input *CreateCourseInput) (*CourseResponse, error) {
	level := models.LevelBeginner
	if input.Level != "" {
		level = models.CourseLevel(input.Level)
	}

	currency := "INR"
	if input.Currency != "" {
		currency = input.Currency
	}

	course := &models.Course{
		TenantID:     tenantID,
		Title:        input.Title,
		Description:  input.Description,
		Thumbnail:    input.Thumbnail,
		Duration:     input.Duration,
		Level:        level,
		Price:        input.Price,
		Currency:     currency,
		InstructorID: instructorID,
	}

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.courseRepo.Create(ctx, course); err != nil {
			return fmt.Errorf("failed to create course: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	resp := ToCourseResponse(course)
	return &resp, nil
}

// GetByID returns a course by ID
func (s *CourseService) GetByID(ctx context.Context, tenantID, courseID uuid.UUID) (*CourseResponse, error) {
	course, err := s.courseRepo.FindByIDWithLessons(ctx, tenantID, courseID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrCourseNotFound
		}
		return nil, fmt.Errorf("failed to get course: %w", err)
	}

	resp := ToCourseResponse(course)
	return &resp, nil
}

// List returns published courses
func (s *CourseService) List(ctx context.Context, tenantID uuid.UUID, level string, page, pageSize int) ([]CourseResponse, int64, error) {
	courses, total, err := s.courseRepo.ListPublished(ctx, tenantID, level, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list courses: %w", err)
	}

	return ToCourseResponses(courses), total, nil
}

// Update updates a course
func (s *CourseService) Update(ctx context.Context, tenantID, courseID uuid.UUID, input *UpdateCourseInput) (*CourseResponse, error) {
	course, err := s.courseRepo.FindByID(ctx, tenantID, courseID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrCourseNotFound
		}
		return nil, fmt.Errorf("failed to find course: %w", err)
	}

	// Apply updates
	if input.Title != nil {
		course.Title = *input.Title
	}
	if input.Description != nil {
		course.Description = *input.Description
	}
	if input.Thumbnail != nil {
		course.Thumbnail = *input.Thumbnail
	}
	if input.Duration != nil {
		course.Duration = *input.Duration
	}
	if input.Level != nil {
		course.Level = models.CourseLevel(*input.Level)
	}
	if input.Price != nil {
		course.Price = *input.Price
	}
	if input.Currency != nil {
		course.Currency = *input.Currency
	}

	err = s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.courseRepo.Update(ctx, tenantID, course); err != nil {
			return fmt.Errorf("failed to update course: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	resp := ToCourseResponse(course)
	return &resp, nil
}

// Delete deletes a course
func (s *CourseService) Delete(ctx context.Context, tenantID, courseID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		return s.courseRepo.Delete(ctx, tenantID, courseID)
	})
}

// Publish publishes a course
func (s *CourseService) Publish(ctx context.Context, tenantID, courseID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		return s.courseRepo.Publish(ctx, tenantID, courseID)
	})
}

// Unpublish unpublishes a course
func (s *CourseService) Unpublish(ctx context.Context, tenantID, courseID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		return s.courseRepo.Unpublish(ctx, tenantID, courseID)
	})
}

// CheckPrerequisites checks if user has completed prerequisites
func (s *CourseService) CheckPrerequisites(ctx context.Context, tenantID, userID, courseID uuid.UUID) (bool, error) {
	prereqIDs, err := s.courseRepo.GetPrerequisites(ctx, tenantID, courseID)
	if err != nil {
		return false, fmt.Errorf("failed to get prerequisites: %w", err)
	}

	if len(prereqIDs) == 0 {
		return true, nil
	}

	completedIDs, err := s.enrollmentRepo.FindCompletedByUser(ctx, tenantID, userID)
	if err != nil {
		return false, fmt.Errorf("failed to get completed courses: %w", err)
	}

	completedSet := make(map[uuid.UUID]bool)
	for _, id := range completedIDs {
		completedSet[id] = true
	}

	for _, prereqID := range prereqIDs {
		if !completedSet[prereqID] {
			return false, nil
		}
	}

	return true, nil
}

// ListByInstructor returns courses by instructor
func (s *CourseService) ListByInstructor(ctx context.Context, tenantID, instructorID uuid.UUID) ([]CourseResponse, error) {
	courses, err := s.courseRepo.ListByInstructor(ctx, tenantID, instructorID)
	if err != nil {
		return nil, fmt.Errorf("failed to list courses: %w", err)
	}

	return ToCourseResponses(courses), nil
}
