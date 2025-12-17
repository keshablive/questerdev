package services

import (
	"context"
	"fmt"

	"quester/internal/modules/social/models"
	"quester/internal/shared/database"
	"quester/internal/shared/events"

	"github.com/google/uuid"
)

// LikeService handles like business logic
type LikeService struct {
	likeRepo    LikeRepository
	postRepo    PostRepository
	commentRepo CommentRepository
	eventBus    *events.EventBus
	tm          database.TransactionManager
}

// NewLikeService creates a new like service
func NewLikeService(
	likeRepo LikeRepository,
	postRepo PostRepository,
	commentRepo CommentRepository,
	eventBus *events.EventBus,
	tm database.TransactionManager,
) *LikeService {
	return &LikeService{
		likeRepo:    likeRepo,
		postRepo:    postRepo,
		commentRepo: commentRepo,
		eventBus:    eventBus,
		tm:          tm,
	}
}

// TogglePostLike toggles a like on a post
func (s *LikeService) TogglePostLike(ctx context.Context, tenantID, userID, postID uuid.UUID) (*ToggleLikeResponse, error) {
	var response *ToggleLikeResponse

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		// Get post and owner
		post, err := s.postRepo.FindByID(ctx, tenantID, postID)
		if err != nil {
			return models.ErrPostNotFound
		}

		hasLiked, err := s.likeRepo.HasLiked(ctx, tenantID, userID, models.TargetTypePost, postID)
		if err != nil {
			return fmt.Errorf("failed to check like status: %w", err)
		}

		if hasLiked {
			// Unlike
			if err := s.likeRepo.Remove(ctx, tenantID, userID, models.TargetTypePost, postID); err != nil {
				return fmt.Errorf("failed to remove like: %w", err)
			}
			s.postRepo.DecrementLikeCount(ctx, tenantID, postID)

			response = &ToggleLikeResponse{
				IsLiked:   false,
				LikeCount: post.LikeCount - 1,
			}
			return nil
		}

		// Check if first like (for notification)
		isFirst, _ := s.likeRepo.IsFirstLike(ctx, tenantID, models.TargetTypePost, postID)

		// Like
		like := &models.Like{
			TenantID:   tenantID,
			UserID:     userID,
			TargetType: models.TargetTypePost,
			TargetID:   postID,
		}

		if err := s.likeRepo.Add(ctx, like); err != nil {
			return fmt.Errorf("failed to add like: %w", err)
		}
		s.postRepo.IncrementLikeCount(ctx, tenantID, postID)

		// Publish event
		if s.eventBus != nil {
			s.eventBus.Publish(ctx, events.EventLikeAdded, tenantID, map[string]interface{}{
				"user_id":     userID.String(),
				"target_type": models.TargetTypePost,
				"target_id":   postID.String(),
				"owner_id":    post.UserID.String(),
				"is_first":    isFirst,
				"total_likes": post.LikeCount + 1,
			})
		}

		response = &ToggleLikeResponse{
			IsLiked:   true,
			LikeCount: post.LikeCount + 1,
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return response, nil
}

// ToggleCommentLike toggles a like on a comment
func (s *LikeService) ToggleCommentLike(ctx context.Context, tenantID, userID, commentID uuid.UUID) (*ToggleLikeResponse, error) {
	var response *ToggleLikeResponse

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		comment, err := s.commentRepo.FindByID(ctx, tenantID, commentID)
		if err != nil {
			return models.ErrCommentNotFound
		}

		hasLiked, err := s.likeRepo.HasLiked(ctx, tenantID, userID, models.TargetTypeComment, commentID)
		if err != nil {
			return fmt.Errorf("failed to check like status: %w", err)
		}

		if hasLiked {
			// Unlike
			if err := s.likeRepo.Remove(ctx, tenantID, userID, models.TargetTypeComment, commentID); err != nil {
				return fmt.Errorf("failed to remove like: %w", err)
			}
			s.commentRepo.DecrementLikeCount(ctx, tenantID, commentID)

			response = &ToggleLikeResponse{
				IsLiked:   false,
				LikeCount: comment.LikeCount - 1,
			}
			return nil
		}

		// Like
		like := &models.Like{
			TenantID:   tenantID,
			UserID:     userID,
			TargetType: models.TargetTypeComment,
			TargetID:   commentID,
		}

		if err := s.likeRepo.Add(ctx, like); err != nil {
			return fmt.Errorf("failed to add like: %w", err)
		}
		s.commentRepo.IncrementLikeCount(ctx, tenantID, commentID)

		response = &ToggleLikeResponse{
			IsLiked:   true,
			LikeCount: comment.LikeCount + 1,
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return response, nil
}
