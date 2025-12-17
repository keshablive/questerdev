package repositories

import (
	"context"

	"quester/internal/modules/quest/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ProgressRepository handles progress data access
type ProgressRepository struct {
	db *gorm.DB
}

// NewProgressRepository creates a new progress repository
func NewProgressRepository(db *gorm.DB) *ProgressRepository {
	return &ProgressRepository{db: db}
}

// Create creates a new progress record
// CRITICAL: TenantID must be set on the progress before calling
func (r *ProgressRepository) Create(ctx context.Context, progress *models.Progress) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(progress).Error
}

// FindByUserAndStep finds progress for a user on a specific step
// CRITICAL: Always filter by TenantID
func (r *ProgressRepository) FindByUserAndStep(ctx context.Context, tenantID, userID, stepID uuid.UUID) (*models.Progress, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var progress models.Progress
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND step_id = ?", tenantID, userID, stepID).
		First(&progress).Error
	if err != nil {
		return nil, err
	}
	return &progress, nil
}

// FindByUserAndQuest finds all progress for a user on a quest
// CRITICAL: Always filter by TenantID
func (r *ProgressRepository) FindByUserAndQuest(ctx context.Context, tenantID, userID, questID uuid.UUID) ([]models.Progress, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var progressList []models.Progress
	err := db.WithContext(ctx).
		Preload("Step").
		Where("tenant_id = ? AND user_id = ? AND quest_id = ?", tenantID, userID, questID).
		Find(&progressList).Error
	return progressList, err
}

// Update updates a progress record
// CRITICAL: Always filter by TenantID
func (r *ProgressRepository) Update(ctx context.Context, tenantID uuid.UUID, progress *models.Progress) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	result := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, progress.ID).
		Updates(progress)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// CountCompleted counts completed steps for a user in a quest
// CRITICAL: Always filter by TenantID
func (r *ProgressRepository) CountCompleted(ctx context.Context, tenantID, userID, questID uuid.UUID) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).
		Model(&models.Progress{}).
		Where("tenant_id = ? AND user_id = ? AND quest_id = ? AND is_completed = ?", tenantID, userID, questID, true).
		Count(&count).Error
	return count, err
}

// FindOrCreate finds existing progress or creates new one
// CRITICAL: Always filter by TenantID
func (r *ProgressRepository) FindOrCreate(ctx context.Context, tenantID, userID, questID, stepID uuid.UUID) (*models.Progress, bool, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var progress models.Progress
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND step_id = ?", tenantID, userID, stepID).
		First(&progress).Error

	if err == nil {
		// Found existing
		return &progress, false, nil
	}

	if err != gorm.ErrRecordNotFound {
		return nil, false, err
	}

	// Create new
	progress = models.Progress{
		TenantID:    tenantID,
		UserID:      userID,
		QuestID:     questID,
		StepID:      stepID,
		IsCompleted: false,
	}
	if err := db.WithContext(ctx).Create(&progress).Error; err != nil {
		return nil, false, err
	}

	return &progress, true, nil
}

// MarkComplete marks a step as completed
// CRITICAL: Always filter by TenantID
func (r *ProgressRepository) MarkComplete(ctx context.Context, tenantID, progressID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	updates := map[string]interface{}{
		"is_completed": true,
		"completed_at": gorm.Expr("NOW()"),
	}
	result := db.WithContext(ctx).
		Model(&models.Progress{}).
		Where("tenant_id = ? AND id = ?", tenantID, progressID).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
