package repositories

import (
	"context"
	"time"

	"quester/internal/modules/lms/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ProgressRepository handles lesson and video progress data access
type ProgressRepository struct {
	db *gorm.DB
}

// NewProgressRepository creates a new progress repository
func NewProgressRepository(db *gorm.DB) *ProgressRepository {
	return &ProgressRepository{db: db}
}

// ==================== Lesson Progress ====================

// CreateLessonProgress creates a new lesson progress record
func (r *ProgressRepository) CreateLessonProgress(ctx context.Context, progress *models.LessonProgress) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(progress).Error
}

// FindLessonProgress finds lesson progress by user and lesson
func (r *ProgressRepository) FindLessonProgress(ctx context.Context, tenantID, userID, lessonID uuid.UUID) (*models.LessonProgress, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var progress models.LessonProgress
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND lesson_id = ?", tenantID, userID, lessonID).
		First(&progress).Error
	if err != nil {
		return nil, err
	}
	return &progress, nil
}

// FindOrCreateLessonProgress gets or creates lesson progress
func (r *ProgressRepository) FindOrCreateLessonProgress(ctx context.Context, tenantID, userID, lessonID, courseID uuid.UUID) (*models.LessonProgress, bool, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var progress models.LessonProgress
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND lesson_id = ?", tenantID, userID, lessonID).
		First(&progress).Error

	if err == nil {
		return &progress, false, nil
	}

	if err != gorm.ErrRecordNotFound {
		return nil, false, err
	}

	progress = models.LessonProgress{
		TenantID: tenantID,
		UserID:   userID,
		LessonID: lessonID,
		CourseID: courseID,
	}
	if err := r.db.WithContext(ctx).Create(&progress).Error; err != nil {
		return nil, false, err
	}

	return &progress, true, nil
}

// MarkLessonComplete marks a lesson as completed
func (r *ProgressRepository) MarkLessonComplete(ctx context.Context, tenantID, progressID uuid.UUID, score *int) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	now := time.Now()
	updates := map[string]interface{}{
		"is_completed": true,
		"completed_at": now,
	}
	if score != nil {
		updates["score"] = *score
	}
	return db.WithContext(ctx).
		Model(&models.LessonProgress{}).
		Where("tenant_id = ? AND id = ?", tenantID, progressID).
		Updates(updates).Error
}

// CountCompletedLessons counts completed lessons for a user in a course
func (r *ProgressRepository) CountCompletedLessons(ctx context.Context, tenantID, userID, courseID uuid.UUID) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).
		Model(&models.LessonProgress{}).
		Where("tenant_id = ? AND user_id = ? AND course_id = ? AND is_completed = ?", tenantID, userID, courseID, true).
		Count(&count).Error
	return count, err
}

// ==================== Video Progress ====================

// FindOrCreateVideoProgress gets or creates video progress
func (r *ProgressRepository) FindOrCreateVideoProgress(ctx context.Context, tenantID, userID, lessonID uuid.UUID) (*models.VideoProgress, bool, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var progress models.VideoProgress
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND lesson_id = ?", tenantID, userID, lessonID).
		First(&progress).Error

	if err == nil {
		return &progress, false, nil
	}

	if err != gorm.ErrRecordNotFound {
		return nil, false, err
	}

	progress = models.VideoProgress{
		TenantID: tenantID,
		UserID:   userID,
		LessonID: lessonID,
	}
	if err := r.db.WithContext(ctx).Create(&progress).Error; err != nil {
		return nil, false, err
	}

	return &progress, true, nil
}

// UpdateVideoProgress updates video watch progress
func (r *ProgressRepository) UpdateVideoProgress(ctx context.Context, tenantID, progressID uuid.UUID, watchedPct, lastPosition int) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Model(&models.VideoProgress{}).
		Where("tenant_id = ? AND id = ?", tenantID, progressID).
		Updates(map[string]interface{}{
			"watched_pct":   watchedPct,
			"last_position": lastPosition,
		}).Error
}

// GetVideoProgress gets video progress for a lesson
func (r *ProgressRepository) GetVideoProgress(ctx context.Context, tenantID, userID, lessonID uuid.UUID) (*models.VideoProgress, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var progress models.VideoProgress
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND lesson_id = ?", tenantID, userID, lessonID).
		First(&progress).Error
	if err != nil {
		return nil, err
	}
	return &progress, nil
}
