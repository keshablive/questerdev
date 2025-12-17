package repositories

import (
	"context"
	"time"

	"quester/internal/modules/lms/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// EnrollmentRepository handles enrollment data access
type EnrollmentRepository struct {
	db *gorm.DB
}

// NewEnrollmentRepository creates a new enrollment repository
func NewEnrollmentRepository(db *gorm.DB) *EnrollmentRepository {
	return &EnrollmentRepository{db: db}
}

// Create creates a new enrollment
func (r *EnrollmentRepository) Create(ctx context.Context, enrollment *models.Enrollment) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(enrollment).Error
}

// FindByID finds an enrollment by ID
func (r *EnrollmentRepository) FindByID(ctx context.Context, tenantID, enrollmentID uuid.UUID) (*models.Enrollment, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var enrollment models.Enrollment
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, enrollmentID).
		First(&enrollment).Error
	if err != nil {
		return nil, err
	}
	return &enrollment, nil
}

// FindByUserAndCourse finds enrollment by user and course
func (r *EnrollmentRepository) FindByUserAndCourse(ctx context.Context, tenantID, userID, courseID uuid.UUID) (*models.Enrollment, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var enrollment models.Enrollment
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND course_id = ?", tenantID, userID, courseID).
		First(&enrollment).Error
	if err != nil {
		return nil, err
	}
	return &enrollment, nil
}

// FindByUser returns all enrollments for a user
func (r *EnrollmentRepository) FindByUser(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.Enrollment, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var enrollments []models.Enrollment
	var total int64

	query := db.WithContext(ctx).
		Model(&models.Enrollment{}).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.
		Order("enrolled_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&enrollments).Error

	return enrollments, total, err
}

// FindCompletedByUser returns completed course IDs for a user
func (r *EnrollmentRepository) FindCompletedByUser(ctx context.Context, tenantID, userID uuid.UUID) ([]uuid.UUID, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var ids []uuid.UUID
	err := db.WithContext(ctx).
		Model(&models.Enrollment{}).
		Where("tenant_id = ? AND user_id = ? AND status = ?", tenantID, userID, models.StatusCompleted).
		Pluck("course_id", &ids).Error
	return ids, err
}

// UpdateProgress updates enrollment progress
func (r *EnrollmentRepository) UpdateProgress(ctx context.Context, tenantID, enrollmentID uuid.UUID, progress int, status models.EnrollmentStatus) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	updates := map[string]interface{}{
		"progress": progress,
		"status":   status,
	}
	if status == models.StatusCompleted {
		now := time.Now()
		updates["completed_at"] = now
	}
	return db.WithContext(ctx).
		Model(&models.Enrollment{}).
		Where("tenant_id = ? AND id = ?", tenantID, enrollmentID).
		Updates(updates).Error
}

// Exists checks if an enrollment exists
func (r *EnrollmentRepository) Exists(ctx context.Context, tenantID, userID, courseID uuid.UUID) (bool, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).
		Model(&models.Enrollment{}).
		Where("tenant_id = ? AND user_id = ? AND course_id = ?", tenantID, userID, courseID).
		Count(&count).Error
	return count > 0, err
}
