package repositories

import (
	"context"

	"quester/internal/modules/gamification/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BadgeRepository handles badge data access
type BadgeRepository struct {
	db *gorm.DB
}

// NewBadgeRepository creates a new badge repository
func NewBadgeRepository(db *gorm.DB) *BadgeRepository {
	return &BadgeRepository{db: db}
}

// Create creates a new badge definition
func (r *BadgeRepository) Create(ctx context.Context, badge *models.Badge) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(badge).Error
}

// FindByID finds a badge by ID
func (r *BadgeRepository) FindByID(ctx context.Context, tenantID, badgeID uuid.UUID) (*models.Badge, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var badge models.Badge
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, badgeID).
		First(&badge).Error
	if err != nil {
		return nil, err
	}
	return &badge, nil
}

// FindAll returns all active badges for a tenant
func (r *BadgeRepository) FindAll(ctx context.Context, tenantID uuid.UUID) ([]models.Badge, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var badges []models.Badge
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND is_active = ?", tenantID, true).
		Order("created_at DESC").
		Find(&badges).Error
	return badges, err
}

// FindAllIncludingInactive returns all badges including inactive ones
func (r *BadgeRepository) FindAllIncludingInactive(ctx context.Context, tenantID uuid.UUID) ([]models.Badge, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var badges []models.Badge
	err := db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("created_at DESC").
		Find(&badges).Error
	return badges, err
}

// Update updates a badge
func (r *BadgeRepository) Update(ctx context.Context, tenantID uuid.UUID, badge *models.Badge) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, badge.ID).
		Save(badge).Error
}

// Delete soft-deletes a badge (sets is_active = false)
func (r *BadgeRepository) Delete(ctx context.Context, tenantID, badgeID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Model(&models.Badge{}).
		Where("tenant_id = ? AND id = ?", tenantID, badgeID).
		Update("is_active", false).Error
}
