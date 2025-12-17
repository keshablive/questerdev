package repositories

import (
	"context"
	"quester/internal/modules/streaming/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ProgressRepository handles watch progress data access
type ProgressRepository struct {
	db *gorm.DB
}

// NewProgressRepository creates a new progress repository
func NewProgressRepository(db *gorm.DB) *ProgressRepository {
	return &ProgressRepository{db: db}
}

// FindByUserAndTarget finds progress record
func (r *ProgressRepository) FindByUserAndTarget(ctx context.Context, tenantID, userID, targetID uuid.UUID, targetType string) (*models.WatchProgress, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var progress models.WatchProgress
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND target_id = ? AND target_type = ?", tenantID, userID, targetID, targetType).
		First(&progress).Error
	return &progress, err
}

// Upsert updates or creates watch progress
func (r *ProgressRepository) Upsert(ctx context.Context, progress *models.WatchProgress) error {
	// GORM's Save will update if primary key exists, or create if not.
	// Since we usually fetch then update, Save is appropriate.
	// Or we can use Clauses(OnConflict).
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Save(progress).Error
}
