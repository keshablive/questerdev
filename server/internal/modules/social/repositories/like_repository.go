package repositories

import (
	"context"

	"quester/internal/modules/social/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// LikeRepository handles like data access
type LikeRepository struct {
	db *gorm.DB
}

// NewLikeRepository creates a new like repository
func NewLikeRepository(db *gorm.DB) *LikeRepository {
	return &LikeRepository{db: db}
}

// Add adds a like
func (r *LikeRepository) Add(ctx context.Context, like *models.Like) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(like).Error
}

// Remove removes a like
func (r *LikeRepository) Remove(ctx context.Context, tenantID, userID uuid.UUID, targetType string, targetID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND target_type = ? AND target_id = ?", tenantID, userID, targetType, targetID).
		Delete(&models.Like{}).Error
}

// HasLiked checks if user has liked a target
func (r *LikeRepository) HasLiked(ctx context.Context, tenantID, userID uuid.UUID, targetType string, targetID uuid.UUID) (bool, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).Model(&models.Like{}).
		Where("tenant_id = ? AND user_id = ? AND target_type = ? AND target_id = ?", tenantID, userID, targetType, targetID).
		Count(&count).Error
	return count > 0, err
}

// CountByTarget returns the like count for a target
func (r *LikeRepository) CountByTarget(ctx context.Context, tenantID uuid.UUID, targetType string, targetID uuid.UUID) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).Model(&models.Like{}).
		Where("tenant_id = ? AND target_type = ? AND target_id = ?", tenantID, targetType, targetID).
		Count(&count).Error
	return count, err
}

// IsFirstLike checks if this would be the first like on a target
func (r *LikeRepository) IsFirstLike(ctx context.Context, tenantID uuid.UUID, targetType string, targetID uuid.UUID) (bool, error) {
	count, err := r.CountByTarget(ctx, tenantID, targetType, targetID)
	return count == 0, err
}

// GetLikers returns users who liked a target
func (r *LikeRepository) GetLikers(ctx context.Context, tenantID uuid.UUID, targetType string, targetID uuid.UUID, limit int) ([]uuid.UUID, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var likes []models.Like
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND target_type = ? AND target_id = ?", tenantID, targetType, targetID).
		Order("created_at DESC").
		Limit(limit).
		Find(&likes).Error

	if err != nil {
		return nil, err
	}

	userIDs := make([]uuid.UUID, len(likes))
	for i, l := range likes {
		userIDs[i] = l.UserID
	}
	return userIDs, nil
}
