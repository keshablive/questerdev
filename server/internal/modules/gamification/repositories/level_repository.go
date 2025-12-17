package repositories

import (
	"context"

	"quester/internal/modules/gamification/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// LevelRepository handles level data access
type LevelRepository struct {
	db *gorm.DB
}

// NewLevelRepository creates a new level repository
func NewLevelRepository(db *gorm.DB) *LevelRepository {
	return &LevelRepository{db: db}
}

// FindOrCreate gets or creates a user's level record
func (r *LevelRepository) FindOrCreate(ctx context.Context, tenantID, userID uuid.UUID) (*models.Level, bool, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var level models.Level
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		First(&level).Error

	if err == nil {
		return &level, false, nil
	}

	if err != gorm.ErrRecordNotFound {
		return nil, false, err
	}

	// Create new level
	level = models.Level{
		TenantID:     tenantID,
		UserID:       userID,
		CurrentLevel: 1,
		TotalXP:      0,
		TotalCoins:   0,
		Tier:         models.TierBronze,
	}
	if err := db.WithContext(ctx).Create(&level).Error; err != nil {
		return nil, false, err
	}

	return &level, true, nil
}

// FindByUserID gets a user's level
func (r *LevelRepository) FindByUserID(ctx context.Context, tenantID, userID uuid.UUID) (*models.Level, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var level models.Level
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		First(&level).Error
	if err != nil {
		return nil, err
	}
	return &level, nil
}

// Update updates a user's level
func (r *LevelRepository) Update(ctx context.Context, tenantID uuid.UUID, level *models.Level) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, level.ID).
		Save(level).Error
}

// GetThresholds returns level thresholds (tenant-specific or global fallback)
func (r *LevelRepository) GetThresholds(ctx context.Context, tenantID uuid.UUID) ([]models.LevelThreshold, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var thresholds []models.LevelThreshold

	// First try tenant-specific thresholds
	err := db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("level ASC").
		Find(&thresholds).Error
	if err != nil {
		return nil, err
	}

	// If no tenant-specific, get global thresholds
	if len(thresholds) == 0 {
		err = db.WithContext(ctx).
			Where("tenant_id IS NULL").
			Order("level ASC").
			Find(&thresholds).Error
		if err != nil {
			return nil, err
		}
	}

	return thresholds, nil
}

// CreateThreshold creates a level threshold
func (r *LevelRepository) CreateThreshold(ctx context.Context, threshold *models.LevelThreshold) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(threshold).Error
}

// CreateThresholds creates multiple level thresholds
func (r *LevelRepository) CreateThresholds(ctx context.Context, thresholds []models.LevelThreshold) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(&thresholds).Error
}
