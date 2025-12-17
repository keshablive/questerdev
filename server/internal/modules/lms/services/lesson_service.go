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

// LessonService handles lesson business logic
type LessonService struct {
	lessonRepo     LessonRepository
	progressRepo   ProgressRepository
	enrollmentRepo EnrollmentRepository
	eventBus       *events.EventBus
	tm             database.TransactionManager
}

// NewLessonService creates a new lesson service
func NewLessonService(
	lessonRepo LessonRepository,
	progressRepo ProgressRepository,
	enrollmentRepo EnrollmentRepository,
	eventBus *events.EventBus,
	tm database.TransactionManager,
) *LessonService {
	return &LessonService{
		lessonRepo:     lessonRepo,
		progressRepo:   progressRepo,
		enrollmentRepo: enrollmentRepo,
		eventBus:       eventBus,
		tm:             tm,
	}
}

// Create creates a new lesson
func (s *LessonService) Create(ctx context.Context, tenantID, courseID uuid.UUID, input *CreateLessonInput) (*LessonResponse, error) {
	// Get next order
	maxOrder, err := s.lessonRepo.GetMaxOrder(ctx, tenantID, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get max order: %w", err)
	}

	contentType := models.ContentText
	if input.ContentType != "" {
		contentType = models.ContentType(input.ContentType)
	}

	lesson := &models.Lesson{
		TenantID:    tenantID,
		CourseID:    courseID,
		Title:       input.Title,
		Content:     input.Content,
		ContentType: contentType,
		VideoURL:    input.VideoURL,
		Duration:    input.Duration,
		Order:       maxOrder + 1,
	}

	err = s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.lessonRepo.Create(ctx, lesson); err != nil {
			return fmt.Errorf("failed to create lesson: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	resp := ToLessonResponse(lesson)
	return &resp, nil
}

// GetByID returns a lesson by ID
func (s *LessonService) GetByID(ctx context.Context, tenantID, lessonID uuid.UUID) (*LessonResponse, error) {
	lesson, err := s.lessonRepo.FindByID(ctx, tenantID, lessonID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrLessonNotFound
		}
		return nil, fmt.Errorf("failed to get lesson: %w", err)
	}

	resp := ToLessonResponse(lesson)
	return &resp, nil
}

// ListByCourse returns lessons for a course
func (s *LessonService) ListByCourse(ctx context.Context, tenantID, courseID uuid.UUID) ([]LessonResponse, error) {
	lessons, err := s.lessonRepo.FindByCourseID(ctx, tenantID, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to list lessons: %w", err)
	}

	return ToLessonResponses(lessons), nil
}

// ListByCourseWithProgress returns lessons with user progress
func (s *LessonService) ListByCourseWithProgress(ctx context.Context, tenantID, userID, courseID uuid.UUID) ([]LessonResponse, error) {
	lessons, err := s.lessonRepo.FindByCourseID(ctx, tenantID, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to list lessons: %w", err)
	}

	responses := make([]LessonResponse, len(lessons))
	for i, l := range lessons {
		resp := ToLessonResponse(&l)

		// Get progress
		progress, _ := s.progressRepo.FindLessonProgress(ctx, tenantID, userID, l.ID)
		if progress != nil {
			resp.IsCompleted = progress.IsCompleted
		}

		// Get video progress if video lesson
		if l.ContentType == models.ContentVideo {
			videoProgress, _ := s.progressRepo.GetVideoProgress(ctx, tenantID, userID, l.ID)
			if videoProgress != nil {
				resp.VideoProgress = videoProgress.WatchedPct
			}
		}

		responses[i] = resp
	}

	return responses, nil
}

// Update updates a lesson
func (s *LessonService) Update(ctx context.Context, tenantID, lessonID uuid.UUID, input *UpdateLessonInput) (*LessonResponse, error) {
	lesson, err := s.lessonRepo.FindByID(ctx, tenantID, lessonID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrLessonNotFound
		}
		return nil, fmt.Errorf("failed to find lesson: %w", err)
	}

	// Apply updates
	if input.Title != nil {
		lesson.Title = *input.Title
	}
	if input.Content != nil {
		lesson.Content = *input.Content
	}
	if input.ContentType != nil {
		lesson.ContentType = models.ContentType(*input.ContentType)
	}
	if input.VideoURL != nil {
		lesson.VideoURL = *input.VideoURL
	}
	if input.Duration != nil {
		lesson.Duration = *input.Duration
	}

	err = s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.lessonRepo.Update(ctx, tenantID, lesson); err != nil {
			return fmt.Errorf("failed to update lesson: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	resp := ToLessonResponse(lesson)
	return &resp, nil
}

// Delete deletes a lesson
func (s *LessonService) Delete(ctx context.Context, tenantID, lessonID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		return s.lessonRepo.Delete(ctx, tenantID, lessonID)
	})
}

// Reorder reorders lessons
func (s *LessonService) Reorder(ctx context.Context, tenantID, courseID uuid.UUID, lessonIDs []uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		for i, lessonID := range lessonIDs {
			if err := s.lessonRepo.UpdateOrder(ctx, tenantID, lessonID, i+1); err != nil {
				return fmt.Errorf("failed to update order: %w", err)
			}
		}
		return nil
	})
}

// CompleteLesson marks a lesson as completed
func (s *LessonService) CompleteLesson(ctx context.Context, tenantID, userID, lessonID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		lesson, err := s.lessonRepo.FindByID(ctx, tenantID, lessonID)
		if err != nil {
			return fmt.Errorf("failed to find lesson: %w", err)
		}

		// Get or create progress
		progress, _, err := s.progressRepo.FindOrCreateLessonProgress(ctx, tenantID, userID, lessonID, lesson.CourseID)
		if err != nil {
			return fmt.Errorf("failed to get progress: %w", err)
		}

		if progress.IsCompleted {
			return nil // Already completed
		}

		// Mark as complete
		if err := s.progressRepo.MarkLessonComplete(ctx, tenantID, progress.ID, nil); err != nil {
			return fmt.Errorf("failed to mark complete: %w", err)
		}

		// Publish event
		if s.eventBus != nil {
			s.eventBus.Publish(ctx, events.EventLessonCompleted, tenantID, map[string]interface{}{
				"user_id":   userID.String(),
				"lesson_id": lessonID.String(),
				"course_id": lesson.CourseID.String(),
			})
		}

		// Check course completion
		// Use a detached context for async check if needed, but here we can just do it in same transaction or AFTER transaction commits.
		// However, checkCourseCompletion reads from DB. If we want it to see the committed changes, it should run AFTER commit or IN current transaction.
		// If checkCourseCompletion updates DB (it does update enrollment), it should be part of this transaction.
		// Code was: go s.checkCourseCompletion(...)
		// Sync check is safer for data consistency. But original code was async `go ...`.
		// If we keep it async, it will run in a separate goroutine and might race or start before commit finishes if not careful, though here we are inside Do() which blocks until commit.
		// Wait, CheckCourseCompletion also does updates. It's better to be synchronous and transactional!
		// Let's make it synchronous within the transaction.
		s.checkCourseCompletion(ctx, tenantID, userID, lesson.CourseID)
		return nil
	})
}

// UpdateVideoProgress updates video watch progress
func (s *LessonService) UpdateVideoProgress(ctx context.Context, tenantID, userID, lessonID uuid.UUID, input *UpdateVideoProgressInput) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		progress, _, err := s.progressRepo.FindOrCreateVideoProgress(ctx, tenantID, userID, lessonID)
		if err != nil {
			return fmt.Errorf("failed to get video progress: %w", err)
		}

		if err := s.progressRepo.UpdateVideoProgress(ctx, tenantID, progress.ID, input.WatchedPct, input.LastPosition); err != nil {
			return fmt.Errorf("failed to update video progress: %w", err)
		}

		// Auto-complete at 80%
		// This calls CompleteLesson which starts another transaction. Nested transactions are supported if using SavePoints (which GORM supports).
		// However, tm.Do usually supports recursive calls if implemented correctly (checking if tx already exists in context).
		// Our GetTxFromContext implementation handles this.
		if input.WatchedPct >= 80 {
			// We should probably call internal complete method or ensure CompleteLesson handles nested transaction.
			// Ideally we just call s.CompleteLesson which will reuse the transaction from context.
			return s.CompleteLesson(ctx, tenantID, userID, lessonID)
		}
		return nil
	})
}

func (s *LessonService) checkCourseCompletion(ctx context.Context, tenantID, userID, courseID uuid.UUID) {
	// Count total lessons
	totalLessons, err := s.lessonRepo.CountByCourse(ctx, tenantID, courseID)
	if err != nil || totalLessons == 0 {
		return
	}

	// Count completed lessons
	completedLessons, err := s.progressRepo.CountCompletedLessons(ctx, tenantID, userID, courseID)
	if err != nil {
		return
	}

	// Calculate progress
	progress := int((completedLessons * 100) / totalLessons)

	// Update enrollment
	enrollment, err := s.enrollmentRepo.FindByUserAndCourse(ctx, tenantID, userID, courseID)
	if err != nil {
		return
	}

	status := models.StatusInProgress
	if progress >= 100 {
		status = models.StatusCompleted

		// Publish course completed event
		if s.eventBus != nil {
			s.eventBus.Publish(ctx, events.EventCourseCompleted, tenantID, map[string]interface{}{
				"user_id":   userID.String(),
				"course_id": courseID.String(),
			})
		}
	}

	s.enrollmentRepo.UpdateProgress(ctx, tenantID, enrollment.ID, progress, status)
}
