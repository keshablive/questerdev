package repositories

import (
	"context"

	"quester/internal/modules/quest/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// StepRepository handles step data access
type StepRepository struct {
	db *gorm.DB
}

// NewStepRepository creates a new step repository
func NewStepRepository(db *gorm.DB) *StepRepository {
	return &StepRepository{db: db}
}

// Create creates a new step
// CRITICAL: TenantID must be set on the step before calling
func (r *StepRepository) Create(ctx context.Context, step *models.Step) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(step).Error
}

// FindByID finds a step by ID within a tenant
// CRITICAL: Always filter by TenantID
func (r *StepRepository) FindByID(ctx context.Context, tenantID, stepID uuid.UUID) (*models.Step, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var step models.Step
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, stepID).
		First(&step).Error
	if err != nil {
		return nil, err
	}
	return &step, nil
}

// FindByQuestID finds all steps for a quest ordered by position
// CRITICAL: Always filter by TenantID
func (r *StepRepository) FindByQuestID(ctx context.Context, tenantID, questID uuid.UUID) ([]models.Step, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var steps []models.Step
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND quest_id = ?", tenantID, questID).
		Order("\"order\" ASC").
		Find(&steps).Error
	return steps, err
}

// Update updates a step
// CRITICAL: Always filter by TenantID
func (r *StepRepository) Update(ctx context.Context, tenantID uuid.UUID, step *models.Step) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	result := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, step.ID).
		Updates(step)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Delete soft deletes a step
// CRITICAL: Always filter by TenantID
func (r *StepRepository) Delete(ctx context.Context, tenantID, stepID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	result := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, stepID).
		Delete(&models.Step{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Reorder updates the order of steps
// CRITICAL: Always filter by TenantID
func (r *StepRepository) Reorder(ctx context.Context, tenantID, questID uuid.UUID, stepIDs []uuid.UUID) error {
	// Reorder already uses a transaction, but we should reuse it if one exists
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i, stepID := range stepIDs {
			result := tx.Model(&models.Step{}).
				Where("tenant_id = ? AND quest_id = ? AND id = ?", tenantID, questID, stepID).
				Update("order", i)
			if result.Error != nil {
				return result.Error
			}
		}
		return nil
	})
}

// CountByQuestID counts steps in a quest
// CRITICAL: Always filter by TenantID
func (r *StepRepository) CountByQuestID(ctx context.Context, tenantID, questID uuid.UUID) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).
		Model(&models.Step{}).
		Where("tenant_id = ? AND quest_id = ?", tenantID, questID).
		Count(&count).Error
	return count, err
}

// GetNextOrder gets the next order value for a new step
// CRITICAL: Always filter by TenantID
func (r *StepRepository) GetNextOrder(ctx context.Context, tenantID, questID uuid.UUID) (int, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var maxOrder int
	err := db.WithContext(ctx).
		Model(&models.Step{}).
		Where("tenant_id = ? AND quest_id = ?", tenantID, questID).
		Select("COALESCE(MAX(\"order\"), -1)").
		Scan(&maxOrder).Error
	if err != nil {
		return 0, err
	}
	return maxOrder + 1, nil
}
