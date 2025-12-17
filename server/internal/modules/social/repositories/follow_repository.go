package repositories

import (
	"context"

	"quester/internal/modules/social/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// FollowRepository handles follow data access
type FollowRepository struct {
	db *gorm.DB
}

// NewFollowRepository creates a new follow repository
func NewFollowRepository(db *gorm.DB) *FollowRepository {
	return &FollowRepository{db: db}
}

// Follow creates a follow relationship
func (r *FollowRepository) Follow(ctx context.Context, follow *models.Follow) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(follow).Error
}

// Unfollow removes a follow relationship
func (r *FollowRepository) Unfollow(ctx context.Context, tenantID, followerID, followingID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND follower_id = ? AND following_id = ?", tenantID, followerID, followingID).
		Delete(&models.Follow{}).Error
}

// IsFollowing checks if user is following another user
func (r *FollowRepository) IsFollowing(ctx context.Context, tenantID, followerID, followingID uuid.UUID) (bool, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).Model(&models.Follow{}).
		Where("tenant_id = ? AND follower_id = ? AND following_id = ?", tenantID, followerID, followingID).
		Count(&count).Error
	return count > 0, err
}

// GetFollowers returns users who follow a user
func (r *FollowRepository) GetFollowers(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]uuid.UUID, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var follows []models.Follow
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.Follow{}).
		Where("tenant_id = ? AND following_id = ?", tenantID, userID).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND following_id = ?", tenantID, userID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&follows).Error

	if err != nil {
		return nil, 0, err
	}

	userIDs := make([]uuid.UUID, len(follows))
	for i, f := range follows {
		userIDs[i] = f.FollowerID
	}
	return userIDs, total, nil
}

// GetFollowing returns users that a user follows
func (r *FollowRepository) GetFollowing(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]uuid.UUID, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var follows []models.Follow
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.Follow{}).
		Where("tenant_id = ? AND follower_id = ?", tenantID, userID).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND follower_id = ?", tenantID, userID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&follows).Error

	if err != nil {
		return nil, 0, err
	}

	userIDs := make([]uuid.UUID, len(follows))
	for i, f := range follows {
		userIDs[i] = f.FollowingID
	}
	return userIDs, total, nil
}

// CountFollowers returns follower count
func (r *FollowRepository) CountFollowers(ctx context.Context, tenantID, userID uuid.UUID) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).Model(&models.Follow{}).
		Where("tenant_id = ? AND following_id = ?", tenantID, userID).
		Count(&count).Error
	return count, err
}

// CountFollowing returns following count
func (r *FollowRepository) CountFollowing(ctx context.Context, tenantID, userID uuid.UUID) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).Model(&models.Follow{}).
		Where("tenant_id = ? AND follower_id = ?", tenantID, userID).
		Count(&count).Error
	return count, err
}
