package services

import (
	"context"

	"quester/internal/modules/social/models"

	"github.com/google/uuid"
)

// PostRepository interface
type PostRepository interface {
	Create(ctx context.Context, post *models.Post) error
	FindByID(ctx context.Context, tenantID, postID uuid.UUID) (*models.Post, error)
	Update(ctx context.Context, tenantID uuid.UUID, post *models.Post) error
	Delete(ctx context.Context, tenantID, postID uuid.UUID) error
	GetFeed(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.Post, int64, error)
	GetByUser(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.Post, int64, error)
	IncrementLikeCount(ctx context.Context, tenantID, postID uuid.UUID) error
	DecrementLikeCount(ctx context.Context, tenantID, postID uuid.UUID) error
	IncrementCommentCount(ctx context.Context, tenantID, postID uuid.UUID) error
	Hide(ctx context.Context, tenantID, postID uuid.UUID) error
	Unhide(ctx context.Context, tenantID, postID uuid.UUID) error
}

// CommentRepository interface
type CommentRepository interface {
	Create(ctx context.Context, comment *models.Comment) error
	FindByID(ctx context.Context, tenantID, commentID uuid.UUID) (*models.Comment, error)
	Update(ctx context.Context, tenantID uuid.UUID, comment *models.Comment) error
	Delete(ctx context.Context, tenantID, commentID uuid.UUID) error
	ListByPost(ctx context.Context, tenantID, postID uuid.UUID, page, pageSize int) ([]models.Comment, int64, error)
	CountByPost(ctx context.Context, tenantID, postID uuid.UUID) (int64, error)
	IncrementLikeCount(ctx context.Context, tenantID, commentID uuid.UUID) error
	DecrementLikeCount(ctx context.Context, tenantID, commentID uuid.UUID) error
	Hide(ctx context.Context, tenantID, commentID uuid.UUID) error
}

// LikeRepository interface
type LikeRepository interface {
	Add(ctx context.Context, like *models.Like) error
	Remove(ctx context.Context, tenantID, userID uuid.UUID, targetType string, targetID uuid.UUID) error
	HasLiked(ctx context.Context, tenantID, userID uuid.UUID, targetType string, targetID uuid.UUID) (bool, error)
	CountByTarget(ctx context.Context, tenantID uuid.UUID, targetType string, targetID uuid.UUID) (int64, error)
	IsFirstLike(ctx context.Context, tenantID uuid.UUID, targetType string, targetID uuid.UUID) (bool, error)
	GetLikers(ctx context.Context, tenantID uuid.UUID, targetType string, targetID uuid.UUID, limit int) ([]uuid.UUID, error)
}

// FollowRepository interface
type FollowRepository interface {
	Follow(ctx context.Context, follow *models.Follow) error
	Unfollow(ctx context.Context, tenantID, followerID, followingID uuid.UUID) error
	IsFollowing(ctx context.Context, tenantID, followerID, followingID uuid.UUID) (bool, error)
	GetFollowers(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]uuid.UUID, int64, error)
	GetFollowing(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]uuid.UUID, int64, error)
	CountFollowers(ctx context.Context, tenantID, userID uuid.UUID) (int64, error)
	CountFollowing(ctx context.Context, tenantID, userID uuid.UUID) (int64, error)
}
