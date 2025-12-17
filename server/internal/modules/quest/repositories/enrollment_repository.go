package repositories

import (
	"context"

	"quester/internal/modules/quest/models"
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
// CRITICAL: TenantID must be set on the enrollment before calling
func (r *EnrollmentRepository) Create(ctx context.Context, enrollment *models.Enrollment) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(enrollment).Error
}

// FindByID finds an enrollment by ID
// CRITICAL: Always filter by TenantID
func (r *EnrollmentRepository) FindByID(ctx context.Context, tenantID, enrollmentID uuid.UUID) (*models.Enrollment, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var enrollment models.Enrollment
	err := db.WithContext(ctx).
		Preload("Quest").
		Where("tenant_id = ? AND id = ?", tenantID, enrollmentID).
		First(&enrollment).Error
	if err != nil {
		return nil, err
	}
	return &enrollment, nil
}

// FindByUserID finds all enrollments for a user
// CRITICAL: Always filter by TenantID
func (r *EnrollmentRepository) FindByUserID(ctx context.Context, tenantID, userID uuid.UUID) ([]models.Enrollment, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var enrollments []models.Enrollment
	err := db.WithContext(ctx).
		Preload("Quest").
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Order("started_at DESC").
		Find(&enrollments).Error
	return enrollments, err
}

// FindByQuestID finds all enrollments for a quest
// CRITICAL: Always filter by TenantID
func (r *EnrollmentRepository) FindByQuestID(ctx context.Context, tenantID, questID uuid.UUID) ([]models.Enrollment, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var enrollments []models.Enrollment
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND quest_id = ?", tenantID, questID).
		Order("started_at DESC").
		Find(&enrollments).Error
	return enrollments, err
}

// FindByUserAndQuest finds a user's enrollment in a specific quest
// CRITICAL: Always filter by TenantID
func (r *EnrollmentRepository) FindByUserAndQuest(ctx context.Context, tenantID, userID, questID uuid.UUID) (*models.Enrollment, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var enrollment models.Enrollment
	err := db.WithContext(ctx).
		Preload("Quest").
		Where("tenant_id = ? AND user_id = ? AND quest_id = ?", tenantID, userID, questID).
		First(&enrollment).Error
	if err != nil {
		return nil, err
	}
	return &enrollment, nil
}

// Update updates an enrollment
// CRITICAL: Always filter by TenantID
func (r *EnrollmentRepository) Update(ctx context.Context, tenantID uuid.UUID, enrollment *models.Enrollment) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	result := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, enrollment.ID).
		Updates(enrollment)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Delete deletes an enrollment (for abandoning)
// CRITICAL: Always filter by TenantID
func (r *EnrollmentRepository) Delete(ctx context.Context, tenantID, enrollmentID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	result := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, enrollmentID).
		Delete(&models.Enrollment{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// CountByQuestID counts active enrollments for a quest
// CRITICAL: Always filter by TenantID
func (r *EnrollmentRepository) CountByQuestID(ctx context.Context, tenantID, questID uuid.UUID) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).
		Model(&models.Enrollment{}).
		Where("tenant_id = ? AND quest_id = ? AND status != ?", tenantID, questID, models.EnrollmentStatusAbandoned).
		Count(&count).Error
	return count, err
}

// UpdateStatus updates enrollment status
// CRITICAL: Always filter by TenantID
func (r *EnrollmentRepository) UpdateStatus(ctx context.Context, tenantID, enrollmentID uuid.UUID, status models.EnrollmentStatus) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	updates := map[string]interface{}{
		"status": status,
	}
	result := db.WithContext(ctx).
		Model(&models.Enrollment{}).
		Where("tenant_id = ? AND id = ?", tenantID, enrollmentID).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
