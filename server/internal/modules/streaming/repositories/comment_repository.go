package repositories

import (
	"context"
	"quester/internal/modules/streaming/models"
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
		Where("tenant_id = ? AND id = ?", tenantID, commentID).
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

// Delete deletes a comment
func (r *CommentRepository) Delete(ctx context.Context, tenantID, commentID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, commentID).
		Delete(&models.Comment{}).Error
}

// ListByVOD returns comments for a VOD
func (r *CommentRepository) ListByVOD(ctx context.Context, tenantID, vodID uuid.UUID, page, pageSize int) ([]models.Comment, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var comments []models.Comment
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.Comment{}).
		Where("tenant_id = ? AND vod_id = ?", tenantID, vodID).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND vod_id = ?", tenantID, vodID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&comments).Error

	return comments, total, err
}
