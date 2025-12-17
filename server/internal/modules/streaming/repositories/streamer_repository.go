package repositories

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"quester/internal/modules/streaming/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// StreamerRepository handles streamer data access
type StreamerRepository struct {
	db *gorm.DB
}

// NewStreamerRepository creates a new streamer repository
func NewStreamerRepository(db *gorm.DB) *StreamerRepository {
	return &StreamerRepository{db: db}
}

// Create creates a streamer application
func (r *StreamerRepository) Create(ctx context.Context, streamer *models.Streamer) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(streamer).Error
}

// FindByUserID finds streamer by user ID
func (r *StreamerRepository) FindByUserID(ctx context.Context, tenantID, userID uuid.UUID) (*models.Streamer, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var streamer models.Streamer
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		First(&streamer).Error
	return &streamer, err
}

// IsApproved checks if user is an approved streamer
func (r *StreamerRepository) IsApproved(ctx context.Context, tenantID, userID uuid.UUID) (bool, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).Model(&models.Streamer{}).
		Where("tenant_id = ? AND user_id = ? AND status = ?", tenantID, userID, models.StreamerApproved).
		Count(&count).Error
	return count > 0, err
}

// Approve approves a streamer and generates stream key
func (r *StreamerRepository) Approve(ctx context.Context, tenantID, userID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	streamKey := generateStreamKey()
	return db.WithContext(ctx).Model(&models.Streamer{}).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Updates(map[string]interface{}{
			"status":     models.StreamerApproved,
			"stream_key": streamKey,
		}).Error
}

// Reject rejects a streamer application
func (r *StreamerRepository) Reject(ctx context.Context, tenantID, userID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Model(&models.Streamer{}).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Update("status", models.StreamerRejected).Error
}

// ListPending lists pending streamer applications
func (r *StreamerRepository) ListPending(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.Streamer, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var streamers []models.Streamer
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.Streamer{}).
		Where("tenant_id = ? AND status = ?", tenantID, models.StreamerPending).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND status = ?", tenantID, models.StreamerPending).
		Order("created_at ASC").
		Offset(offset).Limit(pageSize).
		Find(&streamers).Error

	return streamers, total, err
}

func generateStreamKey() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
