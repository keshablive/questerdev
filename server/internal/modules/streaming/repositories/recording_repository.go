package repositories

import (
	"context"
	"quester/internal/shared/database"

	"quester/internal/modules/streaming/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RecordingRepository handles recording data access
type RecordingRepository struct {
	db *gorm.DB
}

// NewRecordingRepository creates a new recording repository
func NewRecordingRepository(db *gorm.DB) *RecordingRepository {
	return &RecordingRepository{db: db}
}

// Create creates a new recording
func (r *RecordingRepository) Create(ctx context.Context, recording *models.Recording) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(recording).Error
}

// FindByStreamID finds recording by stream ID
func (r *RecordingRepository) FindByStreamID(ctx context.Context, tenantID, streamID uuid.UUID) (*models.Recording, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var recording models.Recording
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND stream_id = ?", tenantID, streamID).
		First(&recording).Error
	return &recording, err
}

// ListByStreamID returns all recordings for a stream
func (r *RecordingRepository) ListByStreamID(ctx context.Context, tenantID, streamID uuid.UUID) ([]models.Recording, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var recordings []models.Recording
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND stream_id = ?", tenantID, streamID).
		Order("created_at DESC").
		Find(&recordings).Error
	return recordings, err
}

// WatchProgressRepository handles watch progress data access
type WatchProgressRepository struct {
	db *gorm.DB
}

// NewWatchProgressRepository creates a new watch progress repository
func NewWatchProgressRepository(db *gorm.DB) *WatchProgressRepository {
	return &WatchProgressRepository{db: db}
}

// FindOrCreate finds or creates watch progress
func (r *WatchProgressRepository) FindOrCreate(ctx context.Context, tenantID, userID uuid.UUID, targetType string, targetID uuid.UUID) (*models.WatchProgress, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var progress models.WatchProgress
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND target_type = ? AND target_id = ?", tenantID, userID, targetType, targetID).
		FirstOrCreate(&progress, models.WatchProgress{
			TenantID:   tenantID,
			UserID:     userID,
			TargetType: targetType,
			TargetID:   targetID,
		}).Error
	return &progress, err
}

// Update updates watch progress
func (r *WatchProgressRepository) Update(ctx context.Context, progress *models.WatchProgress) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Save(progress).Error
}

// GetWatchedMins returns total watched minutes for XP calculation
func (r *WatchProgressRepository) GetWatchedMins(ctx context.Context, tenantID, userID uuid.UUID, targetType string, targetID uuid.UUID) (int, int, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var progress models.WatchProgress
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND target_type = ? AND target_id = ?", tenantID, userID, targetType, targetID).
		First(&progress).Error
	if err != nil {
		return 0, 0, err
	}
	return progress.WatchedMins, progress.LastXPMins, nil
}
