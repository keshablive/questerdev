package repositories

import (
	"context"
	"time"

	"quester/internal/modules/streaming/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// StreamRepository handles stream data access
type StreamRepository struct {
	db *gorm.DB
}

// NewStreamRepository creates a new stream repository
func NewStreamRepository(db *gorm.DB) *StreamRepository {
	return &StreamRepository{db: db}
}

// Create creates a new stream
func (r *StreamRepository) Create(ctx context.Context, stream *models.Stream) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(stream).Error
}

// FindByID finds a stream by ID
func (r *StreamRepository) FindByID(ctx context.Context, tenantID, streamID uuid.UUID) (*models.Stream, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var stream models.Stream
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, streamID).
		First(&stream).Error
	return &stream, err
}

// Update updates a stream
func (r *StreamRepository) Update(ctx context.Context, tenantID uuid.UUID, stream *models.Stream) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, stream.ID).
		Save(stream).Error
}

// Delete deletes a stream
func (r *StreamRepository) Delete(ctx context.Context, tenantID, streamID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, streamID).
		Delete(&models.Stream{}).Error
}

// ListLive returns currently live streams
func (r *StreamRepository) ListLive(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.Stream, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var streams []models.Stream
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.Stream{}).
		Where("tenant_id = ? AND status = ?", tenantID, models.StreamStatusLive).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND status = ?", tenantID, models.StreamStatusLive).
		Order("viewer_count DESC").
		Offset(offset).Limit(pageSize).
		Find(&streams).Error

	return streams, total, err
}

// ListScheduled returns scheduled streams
func (r *StreamRepository) ListScheduled(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.Stream, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var streams []models.Stream
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.Stream{}).
		Where("tenant_id = ? AND status = ? AND scheduled_at > ?", tenantID, models.StreamStatusScheduled, time.Now()).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND status = ? AND scheduled_at > ?", tenantID, models.StreamStatusScheduled, time.Now()).
		Order("scheduled_at ASC").
		Offset(offset).Limit(pageSize).
		Find(&streams).Error

	return streams, total, err
}

// ListByUser returns streams by a user
func (r *StreamRepository) ListByUser(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.Stream, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var streams []models.Stream
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.Stream{}).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&streams).Error

	return streams, total, err
}

// StartStream sets stream to live
func (r *StreamRepository) StartStream(ctx context.Context, tenantID, streamID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	now := time.Now()
	return db.WithContext(ctx).Model(&models.Stream{}).
		Where("tenant_id = ? AND id = ?", tenantID, streamID).
		Updates(map[string]interface{}{
			"status":     models.StreamStatusLive,
			"started_at": now,
		}).Error
}

// EndStream sets stream to ended
func (r *StreamRepository) EndStream(ctx context.Context, tenantID, streamID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	now := time.Now()
	return db.WithContext(ctx).Model(&models.Stream{}).
		Where("tenant_id = ? AND id = ?", tenantID, streamID).
		Updates(map[string]interface{}{
			"status":   models.StreamStatusEnded,
			"ended_at": now,
		}).Error
}

// UpdateViewerCount updates viewer count
func (r *StreamRepository) UpdateViewerCount(ctx context.Context, tenantID, streamID uuid.UUID, count int) error {
	// Not strictly necessary to be in transaction as it's a simple update,
	// but good practice if called within one.
	// Often viewer count updates are high frequency and might bypass TX for perf,
	// but here we follow the pattern for consistency.
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Model(&models.Stream{}).
		Where("tenant_id = ? AND id = ?", tenantID, streamID).
		Update("viewer_count", count).Error
}

// FindByStreamKey finds stream by stream key
func (r *StreamRepository) FindByStreamKey(ctx context.Context, streamKey string) (*models.Stream, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var stream models.Stream
	err := db.WithContext(ctx).
		Where("stream_key = ? AND status = ?", streamKey, models.StreamStatusIdle).
		First(&stream).Error
	return &stream, err
}
