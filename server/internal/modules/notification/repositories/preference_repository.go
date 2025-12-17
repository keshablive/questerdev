package repositories

import (
	"context"

	"quester/internal/modules/notification/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PreferenceRepository handles user preference data access
type PreferenceRepository struct {
	db *gorm.DB
}

// NewPreferenceRepository creates a new preference repository
func NewPreferenceRepository(db *gorm.DB) *PreferenceRepository {
	return &PreferenceRepository{db: db}
}

// FindOrCreate gets or creates user preferences
func (r *PreferenceRepository) FindOrCreate(ctx context.Context, tenantID, userID uuid.UUID) (*models.UserPreference, bool, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var pref models.UserPreference
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		First(&pref).Error

	if err == nil {
		return &pref, false, nil
	}

	if err != gorm.ErrRecordNotFound {
		return nil, false, err
	}

	// Create new preferences with defaults
	pref = models.UserPreference{
		TenantID:     tenantID,
		UserID:       userID,
		InAppEnabled: true,
		PushEnabled:  true,
		EmailEnabled: true,
		SMSEnabled:   false,
		ToastEnabled: true,
	}
	if err := db.WithContext(ctx).Create(&pref).Error; err != nil {
		return nil, false, err
	}

	return &pref, true, nil
}

// FindByUserID finds preferences by user ID
func (r *PreferenceRepository) FindByUserID(ctx context.Context, tenantID, userID uuid.UUID) (*models.UserPreference, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var pref models.UserPreference
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		First(&pref).Error
	if err != nil {
		return nil, err
	}
	return &pref, nil
}

// Update updates user preferences
func (r *PreferenceRepository) Update(ctx context.Context, tenantID uuid.UUID, pref *models.UserPreference) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, pref.ID).
		Save(pref).Error
}
