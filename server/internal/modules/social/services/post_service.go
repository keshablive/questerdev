package services

import (
	"context"
	"encoding/json"
	"fmt"

	"quester/internal/modules/social/models"
	"quester/internal/shared/database"
	"quester/internal/shared/events"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PostService handles post business logic
type PostService struct {
	postRepo PostRepository
	likeRepo LikeRepository
	eventBus *events.EventBus
	tm       database.TransactionManager
}

// NewPostService creates a new post service
func NewPostService(
	postRepo PostRepository,
	likeRepo LikeRepository,
	eventBus *events.EventBus,
	tm database.TransactionManager,
) *PostService {
	return &PostService{
		postRepo: postRepo,
		likeRepo: likeRepo,
		eventBus: eventBus,
		tm:       tm,
	}
}

// Create creates a new post
func (s *PostService) Create(ctx context.Context, tenantID, userID uuid.UUID, input *CreatePostInput) (*PostResponse, error) {
	mediaURLs := ""
	if len(input.MediaURLs) > 0 {
		bytes, _ := json.Marshal(input.MediaURLs)
		mediaURLs = string(bytes)
	}

	post := &models.Post{
		TenantID:  tenantID,
		UserID:    userID,
		Content:   input.Content,
		MediaURLs: mediaURLs,
	}

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.postRepo.Create(ctx, post); err != nil {
			return fmt.Errorf("failed to create post: %w", err)
		}

		// Publish event for XP
		if s.eventBus != nil {
			s.eventBus.Publish(ctx, events.EventPostCreated, tenantID, map[string]interface{}{
				"user_id": userID.String(),
				"post_id": post.ID.String(),
			})
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(post, userID, false), nil
}

// GetByID returns a post by ID
func (s *PostService) GetByID(ctx context.Context, tenantID, postID, viewerID uuid.UUID) (*PostResponse, error) {
	post, err := s.postRepo.FindByID(ctx, tenantID, postID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrPostNotFound
		}
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	// Check if viewer liked this post
	isLiked, _ := s.likeRepo.HasLiked(ctx, tenantID, viewerID, models.TargetTypePost, postID)

	return s.toResponse(post, viewerID, isLiked), nil
}

// GetFeed returns posts from followed users
func (s *PostService) GetFeed(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]PostResponse, int64, error) {
	posts, total, err := s.postRepo.GetFeed(ctx, tenantID, userID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get feed: %w", err)
	}

	responses := make([]PostResponse, len(posts))
	for i, p := range posts {
		isLiked, _ := s.likeRepo.HasLiked(ctx, tenantID, userID, models.TargetTypePost, p.ID)
		responses[i] = *s.toResponse(&p, userID, isLiked)
	}

	return responses, total, nil
}

// GetByUser returns posts by a user
func (s *PostService) GetByUser(ctx context.Context, tenantID, userID, viewerID uuid.UUID, page, pageSize int) ([]PostResponse, int64, error) {
	posts, total, err := s.postRepo.GetByUser(ctx, tenantID, userID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get posts: %w", err)
	}

	responses := make([]PostResponse, len(posts))
	for i, p := range posts {
		isLiked, _ := s.likeRepo.HasLiked(ctx, tenantID, viewerID, models.TargetTypePost, p.ID)
		responses[i] = *s.toResponse(&p, viewerID, isLiked)
	}

	return responses, total, nil
}

// Update updates a post
func (s *PostService) Update(ctx context.Context, tenantID, postID, userID uuid.UUID, input *UpdatePostInput) (*PostResponse, error) {
	post, err := s.postRepo.FindByID(ctx, tenantID, postID)
	if err != nil {
		return nil, models.ErrPostNotFound
	}

	if post.UserID != userID {
		return nil, fmt.Errorf("unauthorized")
	}

	if input.Content != nil {
		post.Content = *input.Content
	}
	if input.MediaURLs != nil {
		bytes, _ := json.Marshal(input.MediaURLs)
		post.MediaURLs = string(bytes)
	}

	err = s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.postRepo.Update(ctx, tenantID, post); err != nil {
			return fmt.Errorf("failed to update post: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.toResponse(post, userID, false), nil
}

// Delete deletes a post
func (s *PostService) Delete(ctx context.Context, tenantID, postID, userID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		post, err := s.postRepo.FindByID(ctx, tenantID, postID)
		if err != nil {
			return models.ErrPostNotFound
		}

		if post.UserID != userID {
			return fmt.Errorf("unauthorized")
		}

		return s.postRepo.Delete(ctx, tenantID, postID)
	})
}

// Hide hides a post (admin)
func (s *PostService) Hide(ctx context.Context, tenantID, postID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		return s.postRepo.Hide(ctx, tenantID, postID)
	})
}

func (s *PostService) toResponse(post *models.Post, viewerID uuid.UUID, isLiked bool) *PostResponse {
	var mediaURLs []string
	if post.MediaURLs != "" {
		json.Unmarshal([]byte(post.MediaURLs), &mediaURLs)
	}

	return &PostResponse{
		ID:           post.ID,
		UserID:       post.UserID,
		Content:      post.Content,
		MediaURLs:    mediaURLs,
		LikeCount:    post.LikeCount,
		CommentCount: post.CommentCount,
		IsLiked:      isLiked,
		CreatedAt:    post.CreatedAt,
	}
}
