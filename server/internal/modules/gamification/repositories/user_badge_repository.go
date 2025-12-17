package repositories

import (
	"context"

	"quester/internal/modules/gamification/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserBadgeRepository handles user badge data access
type UserBadgeRepository struct {
	db *gorm.DB
}

// NewUserBadgeRepository creates a new user badge repository
func NewUserBadgeRepository(db *gorm.DB) *UserBadgeRepository {
	return &UserBadgeRepository{db: db}
}

// Award awards a badge to a user
func (r *UserBadgeRepository) Award(ctx context.Context, userBadge *models.UserBadge) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(userBadge).Error
}

// FindByUser returns all badges earned by a user
func (r *UserBadgeRepository) FindByUser(ctx context.Context, tenantID, userID uuid.UUID) ([]models.UserBadge, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var userBadges []models.UserBadge
	err := db.WithContext(ctx).
		Preload("Badge").
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Order("earned_at DESC").
		Find(&userBadges).Error
	return userBadges, err
}

// HasBadge checks if a user already has a specific badge
func (r *UserBadgeRepository) HasBadge(ctx context.Context, tenantID, userID, badgeID uuid.UUID) (bool, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).
		Model(&models.UserBadge{}).
		Where("tenant_id = ? AND user_id = ? AND badge_id = ?", tenantID, userID, badgeID).
		Count(&count).Error
	return count > 0, err
}

// CountByUser returns the number of badges a user has earned
func (r *UserBadgeRepository) CountByUser(ctx context.Context, tenantID, userID uuid.UUID) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).
		Model(&models.UserBadge{}).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Count(&count).Error
	return count, err
}
