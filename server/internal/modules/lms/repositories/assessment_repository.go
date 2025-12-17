package repositories

import (
	"context"

	"quester/internal/modules/lms/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AssessmentRepository handles assessment data access
type AssessmentRepository struct {
	db *gorm.DB
}

// NewAssessmentRepository creates a new assessment repository
func NewAssessmentRepository(db *gorm.DB) *AssessmentRepository {
	return &AssessmentRepository{db: db}
}

// Create creates a new assessment
func (r *AssessmentRepository) Create(ctx context.Context, assessment *models.Assessment) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(assessment).Error
}

// FindByID finds an assessment by ID
func (r *AssessmentRepository) FindByID(ctx context.Context, tenantID, assessmentID uuid.UUID) (*models.Assessment, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var assessment models.Assessment
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, assessmentID).
		First(&assessment).Error
	if err != nil {
		return nil, err
	}
	return &assessment, nil
}

// FindByLessonID finds assessment by lesson ID
func (r *AssessmentRepository) FindByLessonID(ctx context.Context, tenantID, lessonID uuid.UUID) (*models.Assessment, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var assessment models.Assessment
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND lesson_id = ?", tenantID, lessonID).
		First(&assessment).Error
	if err != nil {
		return nil, err
	}
	return &assessment, nil
}

// Update updates an assessment
func (r *AssessmentRepository) Update(ctx context.Context, tenantID uuid.UUID, assessment *models.Assessment) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, assessment.ID).
		Save(assessment).Error
}

// Delete deletes an assessment
func (r *AssessmentRepository) Delete(ctx context.Context, tenantID, assessmentID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, assessmentID).
		Delete(&models.Assessment{}).Error
}

// ==================== Assessment Attempts ====================

// CreateAttempt creates a new assessment attempt
func (r *AssessmentRepository) CreateAttempt(ctx context.Context, attempt *models.AssessmentAttempt) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(attempt).Error
}

// CountAttempts counts attempts for a user on an assessment
func (r *AssessmentRepository) CountAttempts(ctx context.Context, tenantID, userID, assessmentID uuid.UUID) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).
		Model(&models.AssessmentAttempt{}).
		Where("tenant_id = ? AND user_id = ? AND assessment_id = ?", tenantID, userID, assessmentID).
		Count(&count).Error
	return count, err
}

// GetAttempts returns all attempts for a user on an assessment
func (r *AssessmentRepository) GetAttempts(ctx context.Context, tenantID, userID, assessmentID uuid.UUID) ([]models.AssessmentAttempt, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var attempts []models.AssessmentAttempt
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND assessment_id = ?", tenantID, userID, assessmentID).
		Order("attempted_at DESC").
		Find(&attempts).Error
	return attempts, err
}

// GetBestAttempt returns the highest scoring attempt for a user
func (r *AssessmentRepository) GetBestAttempt(ctx context.Context, tenantID, userID, assessmentID uuid.UUID) (*models.AssessmentAttempt, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var attempt models.AssessmentAttempt
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND assessment_id = ?", tenantID, userID, assessmentID).
		Order("score DESC").
		First(&attempt).Error
	if err != nil {
		return nil, err
	}
	return &attempt, nil
}

// HasPassedAttempt checks if user has a passing attempt
func (r *AssessmentRepository) HasPassedAttempt(ctx context.Context, tenantID, userID, assessmentID uuid.UUID) (bool, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).
		Model(&models.AssessmentAttempt{}).
		Where("tenant_id = ? AND user_id = ? AND assessment_id = ? AND passed = ?", tenantID, userID, assessmentID, true).
		Count(&count).Error
	return count > 0, err
}
