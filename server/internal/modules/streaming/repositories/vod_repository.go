package repositories

import (
	"context"
	"quester/internal/shared/database"

	"quester/internal/modules/streaming/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// VODRepository handles VOD data access
type VODRepository struct {
	db *gorm.DB
}

// NewVODRepository creates a new VOD repository
func NewVODRepository(db *gorm.DB) *VODRepository {
	return &VODRepository{db: db}
}

// Create creates a new VOD
func (r *VODRepository) Create(ctx context.Context, vod *models.VOD) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(vod).Error
}

// FindByID finds a VOD by ID
func (r *VODRepository) FindByID(ctx context.Context, tenantID, vodID uuid.UUID) (*models.VOD, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var vod models.VOD
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ? AND is_published = true", tenantID, vodID).
		First(&vod).Error
	return &vod, err
}

// Update updates a VOD
func (r *VODRepository) Update(ctx context.Context, tenantID uuid.UUID, vod *models.VOD) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, vod.ID).
		Save(vod).Error
}

// Delete deletes a VOD
func (r *VODRepository) Delete(ctx context.Context, tenantID, vodID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, vodID).
		Delete(&models.VOD{}).Error
}

// List returns published VODs
func (r *VODRepository) List(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.VOD, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var vods []models.VOD
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.VOD{}).
		Where("tenant_id = ? AND is_published = true", tenantID).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND is_published = true", tenantID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&vods).Error

	return vods, total, err
}

// ListByUser returns VODs by a user
func (r *VODRepository) ListByUser(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.VOD, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var vods []models.VOD
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.VOD{}).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&vods).Error

	return vods, total, err
}

// IncrementViewCount increments view count
func (r *VODRepository) IncrementViewCount(ctx context.Context, tenantID, vodID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Model(&models.VOD{}).
		Where("tenant_id = ? AND id = ?", tenantID, vodID).
		UpdateColumn("view_count", gorm.Expr("view_count + 1")).Error
}
