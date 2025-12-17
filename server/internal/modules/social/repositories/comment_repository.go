package repositories

import (
	"context"

	"quester/internal/modules/social/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CommentRepository handles comment data access
type CommentRepository struct {
	db *gorm.DB
}

// NewCommentRepository creates a new comment repository
func NewCommentRepository(db *gorm.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

// Create creates a new comment
func (r *CommentRepository) Create(ctx context.Context, comment *models.Comment) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(comment).Error
}

// FindByID finds a comment by ID
func (r *CommentRepository) FindByID(ctx context.Context, tenantID, commentID uuid.UUID) (*models.Comment, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var comment models.Comment
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ? AND is_hidden = false", tenantID, commentID).
		First(&comment).Error
	return &comment, err
}

// Update updates a comment
func (r *CommentRepository) Update(ctx context.Context, tenantID uuid.UUID, comment *models.Comment) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, comment.ID).
		Save(comment).Error
}

// Delete soft deletes a comment
func (r *CommentRepository) Delete(ctx context.Context, tenantID, commentID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, commentID).
		Delete(&models.Comment{}).Error
}

// ListByPost returns top-level comments for a post
func (r *CommentRepository) ListByPost(ctx context.Context, tenantID, postID uuid.UUID, page, pageSize int) ([]models.Comment, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var comments []models.Comment
	var total int64

	offset := (page - 1) * pageSize

	// Count top-level comments only
	db.WithContext(ctx).Model(&models.Comment{}).
		Where("tenant_id = ? AND post_id = ? AND parent_id IS NULL AND is_hidden = false", tenantID, postID).
		Count(&total)

	// Get top-level comments with nested replies
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND post_id = ? AND parent_id IS NULL AND is_hidden = false", tenantID, postID).
		Preload("Replies", "is_hidden = false").
		Order("created_at ASC").
		Offset(offset).Limit(pageSize).
		Find(&comments).Error

	return comments, total, err
}

// CountByPost returns the comment count for a post
func (r *CommentRepository) CountByPost(ctx context.Context, tenantID, postID uuid.UUID) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).Model(&models.Comment{}).
		Where("tenant_id = ? AND post_id = ? AND is_hidden = false", tenantID, postID).
		Count(&count).Error
	return count, err
}

// IncrementLikeCount increments the like count
func (r *CommentRepository) IncrementLikeCount(ctx context.Context, tenantID, commentID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Model(&models.Comment{}).
		Where("tenant_id = ? AND id = ?", tenantID, commentID).
		UpdateColumn("like_count", gorm.Expr("like_count + 1")).Error
}

// DecrementLikeCount decrements the like count
func (r *CommentRepository) DecrementLikeCount(ctx context.Context, tenantID, commentID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Model(&models.Comment{}).
		Where("tenant_id = ? AND id = ?", tenantID, commentID).
		UpdateColumn("like_count", gorm.Expr("GREATEST(like_count - 1, 0)")).Error
}

// Hide hides a comment (admin moderation)
func (r *CommentRepository) Hide(ctx context.Context, tenantID, commentID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Model(&models.Comment{}).
		Where("tenant_id = ? AND id = ?", tenantID, commentID).
		Update("is_hidden", true).Error
}
