package repositories

import (
	"context"

	"quester/internal/modules/lms/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CourseRepository handles course data access
type CourseRepository struct {
	db *gorm.DB
}

// NewCourseRepository creates a new course repository
func NewCourseRepository(db *gorm.DB) *CourseRepository {
	return &CourseRepository{db: db}
}

// Create creates a new course
func (r *CourseRepository) Create(ctx context.Context, course *models.Course) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(course).Error
}

// FindByID finds a course by ID
func (r *CourseRepository) FindByID(ctx context.Context, tenantID, courseID uuid.UUID) (*models.Course, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var course models.Course
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, courseID).
		First(&course).Error
	if err != nil {
		return nil, err
	}
	return &course, nil
}

// FindByIDWithLessons finds a course with its lessons
func (r *CourseRepository) FindByIDWithLessons(ctx context.Context, tenantID, courseID uuid.UUID) (*models.Course, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var course models.Course
	err := db.WithContext(ctx).
		Preload("Lessons", func(db *gorm.DB) *gorm.DB {
			return db.Order("\"order\" ASC")
		}).
		Preload("Prerequisites").
		Where("tenant_id = ? AND id = ?", tenantID, courseID).
		First(&course).Error
	if err != nil {
		return nil, err
	}
	return &course, nil
}

// ListPublished returns published courses for a tenant
func (r *CourseRepository) ListPublished(ctx context.Context, tenantID uuid.UUID, level string, page, pageSize int) ([]models.Course, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var courses []models.Course
	var total int64

	query := db.WithContext(ctx).
		Model(&models.Course{}).
		Where("tenant_id = ? AND is_published = ?", tenantID, true)

	if level != "" {
		query = query.Where("level = ?", level)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&courses).Error

	return courses, total, err
}

// ListByInstructor returns courses by instructor
func (r *CourseRepository) ListByInstructor(ctx context.Context, tenantID, instructorID uuid.UUID) ([]models.Course, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var courses []models.Course
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND instructor_id = ?", tenantID, instructorID).
		Order("created_at DESC").
		Find(&courses).Error
	return courses, err
}

// Update updates a course
func (r *CourseRepository) Update(ctx context.Context, tenantID uuid.UUID, course *models.Course) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, course.ID).
		Save(course).Error
}

// Delete soft-deletes a course
func (r *CourseRepository) Delete(ctx context.Context, tenantID, courseID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, courseID).
		Delete(&models.Course{}).Error
}

// Publish sets is_published to true
func (r *CourseRepository) Publish(ctx context.Context, tenantID, courseID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Model(&models.Course{}).
		Where("tenant_id = ? AND id = ?", tenantID, courseID).
		Update("is_published", true).Error
}

// Unpublish sets is_published to false
func (r *CourseRepository) Unpublish(ctx context.Context, tenantID, courseID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Model(&models.Course{}).
		Where("tenant_id = ? AND id = ?", tenantID, courseID).
		Update("is_published", false).Error
}

// GetPrerequisites returns prerequisite course IDs
func (r *CourseRepository) GetPrerequisites(ctx context.Context, tenantID, courseID uuid.UUID) ([]uuid.UUID, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var prereqs []models.CoursePrerequisite
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND course_id = ?", tenantID, courseID).
		Find(&prereqs).Error
	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, len(prereqs))
	for i, p := range prereqs {
		ids[i] = p.PrerequisiteCourseID
	}
	return ids, nil
}

// AddPrerequisite adds a prerequisite course
func (r *CourseRepository) AddPrerequisite(ctx context.Context, prereq *models.CoursePrerequisite) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(prereq).Error
}

// RemovePrerequisite removes a prerequisite course
func (r *CourseRepository) RemovePrerequisite(ctx context.Context, tenantID, courseID, prereqCourseID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND course_id = ? AND prerequisite_course_id = ?", tenantID, courseID, prereqCourseID).
		Delete(&models.CoursePrerequisite{}).Error
}
