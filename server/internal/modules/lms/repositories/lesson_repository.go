package repositories

import (
	"context"

	"quester/internal/modules/lms/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// LessonRepository handles lesson data access
type LessonRepository struct {
	db *gorm.DB
}

// NewLessonRepository creates a new lesson repository
func NewLessonRepository(db *gorm.DB) *LessonRepository {
	return &LessonRepository{db: db}
}

// Create creates a new lesson
func (r *LessonRepository) Create(ctx context.Context, lesson *models.Lesson) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(lesson).Error
}

// FindByID finds a lesson by ID
func (r *LessonRepository) FindByID(ctx context.Context, tenantID, lessonID uuid.UUID) (*models.Lesson, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var lesson models.Lesson
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, lessonID).
		First(&lesson).Error
	if err != nil {
		return nil, err
	}
	return &lesson, nil
}

// FindByCourseID returns lessons for a course ordered by position
func (r *LessonRepository) FindByCourseID(ctx context.Context, tenantID, courseID uuid.UUID) ([]models.Lesson, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var lessons []models.Lesson
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND course_id = ?", tenantID, courseID).
		Order("\"order\" ASC").
		Find(&lessons).Error
	return lessons, err
}

// Update updates a lesson
func (r *LessonRepository) Update(ctx context.Context, tenantID uuid.UUID, lesson *models.Lesson) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, lesson.ID).
		Save(lesson).Error
}

// Delete deletes a lesson
func (r *LessonRepository) Delete(ctx context.Context, tenantID, lessonID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, lessonID).
		Delete(&models.Lesson{}).Error
}

// CountByCourse returns the number of lessons in a course
func (r *LessonRepository) CountByCourse(ctx context.Context, tenantID, courseID uuid.UUID) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).
		Model(&models.Lesson{}).
		Where("tenant_id = ? AND course_id = ?", tenantID, courseID).
		Count(&count).Error
	return count, err
}

// GetMaxOrder returns the maximum order value for lessons in a course
func (r *LessonRepository) GetMaxOrder(ctx context.Context, tenantID, courseID uuid.UUID) (int, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var maxOrder int
	err := db.WithContext(ctx).
		Model(&models.Lesson{}).
		Where("tenant_id = ? AND course_id = ?", tenantID, courseID).
		Select("COALESCE(MAX(\"order\"), 0)").
		Scan(&maxOrder).Error
	return maxOrder, err
}

// UpdateOrder updates the order of a lesson
func (r *LessonRepository) UpdateOrder(ctx context.Context, tenantID, lessonID uuid.UUID, order int) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Model(&models.Lesson{}).
		Where("tenant_id = ? AND id = ?", tenantID, lessonID).
		Update("order", order).Error
}
