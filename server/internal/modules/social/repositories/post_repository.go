package repositories

import (
	"context"

	"quester/internal/modules/social/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PostRepository handles post data access
type PostRepository struct {
	db *gorm.DB
}

// NewPostRepository creates a new post repository
func NewPostRepository(db *gorm.DB) *PostRepository {
	return &PostRepository{db: db}
}

// Create creates a new post
func (r *PostRepository) Create(ctx context.Context, post *models.Post) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(post).Error
}

// FindByID finds a post by ID
func (r *PostRepository) FindByID(ctx context.Context, tenantID, postID uuid.UUID) (*models.Post, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var post models.Post
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ? AND is_hidden = false", tenantID, postID).
		First(&post).Error
	return &post, err
}

// Update updates a post
func (r *PostRepository) Update(ctx context.Context, tenantID uuid.UUID, post *models.Post) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, post.ID).
		Save(post).Error
}

// Delete soft deletes a post
func (r *PostRepository) Delete(ctx context.Context, tenantID, postID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, postID).
		Delete(&models.Post{}).Error
}

// GetFeed returns posts from users the current user follows
func (r *PostRepository) GetFeed(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.Post, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var posts []models.Post
	var total int64

	offset := (page - 1) * pageSize

	// Subquery for followed user IDs
	followSubquery := db.Model(&models.Follow{}).
		Select("following_id").
		Where("tenant_id = ? AND follower_id = ?", tenantID, userID)

	// Count total
	db.WithContext(ctx).Model(&models.Post{}).
		Where("tenant_id = ? AND is_hidden = false AND (user_id IN (?) OR user_id = ?)", tenantID, followSubquery, userID).
		Count(&total)

	// Get posts
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND is_hidden = false AND (user_id IN (?) OR user_id = ?)", tenantID, followSubquery, userID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&posts).Error

	return posts, total, err
}

// GetByUser returns posts by a user
func (r *PostRepository) GetByUser(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.Post, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var posts []models.Post
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.Post{}).
		Where("tenant_id = ? AND user_id = ? AND is_hidden = false", tenantID, userID).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND is_hidden = false", tenantID, userID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&posts).Error

	return posts, total, err
}

// IncrementLikeCount increments the like count
func (r *PostRepository) IncrementLikeCount(ctx context.Context, tenantID, postID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Model(&models.Post{}).
		Where("tenant_id = ? AND id = ?", tenantID, postID).
		UpdateColumn("like_count", gorm.Expr("like_count + 1")).Error
}

// DecrementLikeCount decrements the like count
func (r *PostRepository) DecrementLikeCount(ctx context.Context, tenantID, postID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Model(&models.Post{}).
		Where("tenant_id = ? AND id = ?", tenantID, postID).
		UpdateColumn("like_count", gorm.Expr("GREATEST(like_count - 1, 0)")).Error
}

// IncrementCommentCount increments the comment count
func (r *PostRepository) IncrementCommentCount(ctx context.Context, tenantID, postID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Model(&models.Post{}).
		Where("tenant_id = ? AND id = ?", tenantID, postID).
		UpdateColumn("comment_count", gorm.Expr("comment_count + 1")).Error
}

// Hide hides a post (admin moderation)
func (r *PostRepository) Hide(ctx context.Context, tenantID, postID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Model(&models.Post{}).
		Where("tenant_id = ? AND id = ?", tenantID, postID).
		Update("is_hidden", true).Error
}

// Unhide unhides a post
func (r *PostRepository) Unhide(ctx context.Context, tenantID, postID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Model(&models.Post{}).
		Where("tenant_id = ? AND id = ?", tenantID, postID).
		Update("is_hidden", false).Error
}
