package services

import (
	"context"
	"fmt"

	"quester/internal/modules/social/models"
	"quester/internal/shared/database"
	"quester/internal/shared/events"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CommentService handles comment business logic
type CommentService struct {
	commentRepo CommentRepository
	postRepo    PostRepository
	likeRepo    LikeRepository
	eventBus    *events.EventBus
	tm          database.TransactionManager
}

// NewCommentService creates a new comment service
func NewCommentService(
	commentRepo CommentRepository,
	postRepo PostRepository,
	likeRepo LikeRepository,
	eventBus *events.EventBus,
	tm database.TransactionManager,
) *CommentService {
	return &CommentService{
		commentRepo: commentRepo,
		postRepo:    postRepo,
		likeRepo:    likeRepo,
		eventBus:    eventBus,
		tm:          tm,
	}
}

// Create creates a new comment
func (s *CommentService) Create(ctx context.Context, tenantID, userID, postID uuid.UUID, input *CreateCommentInput) (*CommentResponse, error) {
	var comment *models.Comment

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		// Verify post exists
		_, err := s.postRepo.FindByID(ctx, tenantID, postID)
		if err != nil {
			return models.ErrPostNotFound
		}

		comment = &models.Comment{
			TenantID: tenantID,
			PostID:   postID,
			UserID:   userID,
			ParentID: input.ParentID,
			Content:  input.Content,
		}

		if err := s.commentRepo.Create(ctx, comment); err != nil {
			return fmt.Errorf("failed to create comment: %w", err)
		}

		// Increment post comment count
		s.postRepo.IncrementCommentCount(ctx, tenantID, postID)

		// Publish event for XP
		if s.eventBus != nil {
			s.eventBus.Publish(ctx, events.EventCommentCreated, tenantID, map[string]interface{}{
				"user_id":    userID.String(),
				"comment_id": comment.ID.String(),
				"post_id":    postID.String(),
			})
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(comment, userID, false), nil
}

// ListByPost returns comments for a post
func (s *CommentService) ListByPost(ctx context.Context, tenantID, postID, viewerID uuid.UUID, page, pageSize int) ([]CommentResponse, int64, error) {
	comments, total, err := s.commentRepo.ListByPost(ctx, tenantID, postID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list comments: %w", err)
	}

	responses := make([]CommentResponse, len(comments))
	for i, c := range comments {
		isLiked, _ := s.likeRepo.HasLiked(ctx, tenantID, viewerID, models.TargetTypeComment, c.ID)
		resp := s.toResponse(&c, viewerID, isLiked)

		// Add replies
		if len(c.Replies) > 0 {
			resp.Replies = make([]CommentResponse, len(c.Replies))
			for j, r := range c.Replies {
				replyLiked, _ := s.likeRepo.HasLiked(ctx, tenantID, viewerID, models.TargetTypeComment, r.ID)
				resp.Replies[j] = *s.toResponse(&r, viewerID, replyLiked)
			}
		}

		responses[i] = *resp
	}

	return responses, total, nil
}

// Update updates a comment
func (s *CommentService) Update(ctx context.Context, tenantID, commentID, userID uuid.UUID, input *UpdateCommentInput) (*CommentResponse, error) {
	comment, err := s.commentRepo.FindByID(ctx, tenantID, commentID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrCommentNotFound
		}
		return nil, fmt.Errorf("failed to find comment: %w", err)
	}

	if comment.UserID != userID {
		return nil, fmt.Errorf("unauthorized")
	}

	comment.Content = input.Content

	err = s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.commentRepo.Update(ctx, tenantID, comment); err != nil {
			return fmt.Errorf("failed to update comment: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.toResponse(comment, userID, false), nil
}

// Delete deletes a comment
func (s *CommentService) Delete(ctx context.Context, tenantID, commentID, userID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		comment, err := s.commentRepo.FindByID(ctx, tenantID, commentID)
		if err != nil {
			return models.ErrCommentNotFound
		}

		if comment.UserID != userID {
			return fmt.Errorf("unauthorized")
		}

		return s.commentRepo.Delete(ctx, tenantID, commentID)
	})
}

// Hide hides a comment (admin)
func (s *CommentService) Hide(ctx context.Context, tenantID, commentID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		return s.commentRepo.Hide(ctx, tenantID, commentID)
	})
}

func (s *CommentService) toResponse(comment *models.Comment, viewerID uuid.UUID, isLiked bool) *CommentResponse {
	return &CommentResponse{
		ID:        comment.ID,
		PostID:    comment.PostID,
		UserID:    comment.UserID,
		ParentID:  comment.ParentID,
		Content:   comment.Content,
		LikeCount: comment.LikeCount,
		IsLiked:   isLiked,
		CreatedAt: comment.CreatedAt,
	}
}
