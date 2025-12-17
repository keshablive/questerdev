package services

import (
	"context"
	"fmt"
	"time"

	"quester/internal/modules/streaming/models"
	"quester/internal/shared/database"
	"quester/internal/shared/events"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// VODService handles VOD business logic
type VODService struct {
	vodRepo      VODRepository
	streamerRepo StreamerRepository
	commentRepo  CommentRepository
	eventBus     *events.EventBus
	tm           database.TransactionManager
}

// NewVODService creates a new VOD service
func NewVODService(
	vodRepo VODRepository,
	streamerRepo StreamerRepository,
	commentRepo CommentRepository,
	eventBus *events.EventBus,
	tm database.TransactionManager,
) *VODService {
	return &VODService{
		vodRepo:      vodRepo,
		streamerRepo: streamerRepo,
		commentRepo:  commentRepo,
		eventBus:     eventBus,
		tm:           tm,
	}
}

// Create creates a new VOD
func (s *VODService) Create(ctx context.Context, tenantID, userID uuid.UUID, input *CreateVODInput) (*VODResponse, error) {
	var vod *models.VOD

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		// Verify user is approved streamer
		isApproved, err := s.streamerRepo.IsApproved(ctx, tenantID, userID)
		if err != nil {
			return fmt.Errorf("failed to check streamer status: %w", err)
		}
		if !isApproved {
			return models.ErrNotApprovedStreamer
		}

		vod = &models.VOD{
			TenantID:    tenantID,
			UserID:      userID,
			Title:       input.Title,
			Description: input.Description,
			VideoURL:    input.VideoURL,
			Thumbnail:   input.Thumbnail,
			Duration:    input.Duration,
			IsPublished: true,
		}

		if err := s.vodRepo.Create(ctx, vod); err != nil {
			return fmt.Errorf("failed to create VOD: %w", err)
		}

		// Publish event for XP
		if s.eventBus != nil {
			s.eventBus.Publish(ctx, events.EventVODPublished, tenantID, map[string]interface{}{
				"user_id": userID.String(),
				"vod_id":  vod.ID.String(),
				"title":   input.Title,
			})
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(vod), nil
}

// GetByID returns a VOD by ID
func (s *VODService) GetByID(ctx context.Context, tenantID, vodID uuid.UUID) (*VODResponse, error) {
	vod, err := s.vodRepo.FindByID(ctx, tenantID, vodID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrVODNotFound
		}
		return nil, err
	}

	// Increment view count
	s.vodRepo.IncrementViewCount(ctx, tenantID, vodID)

	return s.toResponse(vod), nil
}

// List returns published VODs
func (s *VODService) List(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]VODResponse, int64, error) {
	vods, total, err := s.vodRepo.List(ctx, tenantID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]VODResponse, len(vods))
	for i, vod := range vods {
		responses[i] = *s.toResponse(&vod)
	}

	return responses, total, nil
}

// Update updates a VOD
func (s *VODService) Update(ctx context.Context, tenantID, vodID, userID uuid.UUID, input *UpdateVODInput) (*VODResponse, error) {
	var vod *models.VOD

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		var err error
		vod, err = s.vodRepo.FindByID(ctx, tenantID, vodID)
		if err != nil {
			return models.ErrVODNotFound
		}

		if vod.UserID != userID {
			return fmt.Errorf("unauthorized")
		}

		if input.Title != nil {
			vod.Title = *input.Title
		}
		if input.Description != nil {
			vod.Description = *input.Description
		}
		if input.Thumbnail != nil {
			vod.Thumbnail = *input.Thumbnail
		}
		if input.IsPublished != nil {
			vod.IsPublished = *input.IsPublished
		}

		if err := s.vodRepo.Update(ctx, tenantID, vod); err != nil {
			return fmt.Errorf("failed to update VOD: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(vod), nil
}

// Delete deletes a VOD
func (s *VODService) Delete(ctx context.Context, tenantID, vodID, userID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		vod, err := s.vodRepo.FindByID(ctx, tenantID, vodID)
		if err != nil {
			return models.ErrVODNotFound
		}

		if vod.UserID != userID {
			return fmt.Errorf("unauthorized")
		}

		return s.vodRepo.Delete(ctx, tenantID, vodID)
	})
}

// CommentResponse response for comment
type CommentResponse struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	VODID     uuid.UUID `json:"vod_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// AddComment adds a comment to a VOD
func (s *VODService) AddComment(ctx context.Context, tenantID, userID, vodID uuid.UUID, content string) (*CommentResponse, error) {
	var comment *models.Comment

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		// 1. Verify VOD exists
		vod, err := s.vodRepo.FindByID(ctx, tenantID, vodID)
		if err != nil {
			return models.ErrVODNotFound
		}

		comment = &models.Comment{
			TenantID: tenantID,
			UserID:   userID,
			VODID:    vodID,
			Content:  content,
		}

		if err := s.commentRepo.Create(ctx, comment); err != nil {
			return fmt.Errorf("failed to create comment: %w", err)
		}

		// Publish event
		if s.eventBus != nil {
			s.eventBus.Publish(ctx, events.EventCommentCreated, tenantID, map[string]interface{}{
				"user_id": userID.String(),
				"vod_id":  vodID.String(),
				"title":   vod.Title,
				"content": content,
			})
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &CommentResponse{
		ID:        comment.ID,
		UserID:    comment.UserID,
		VODID:     comment.VODID,
		Content:   comment.Content,
		CreatedAt: comment.CreatedAt,
	}, nil
}

// GetComments returns comments for a VOD
func (s *VODService) GetComments(ctx context.Context, tenantID, vodID uuid.UUID, page, pageSize int) ([]CommentResponse, int64, error) {
	// Verify VOD exists
	if _, err := s.vodRepo.FindByID(ctx, tenantID, vodID); err != nil {
		return nil, 0, models.ErrVODNotFound
	}

	comments, total, err := s.commentRepo.ListByVOD(ctx, tenantID, vodID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]CommentResponse, len(comments))
	for i, c := range comments {
		responses[i] = CommentResponse{
			ID:        c.ID,
			UserID:    c.UserID,
			VODID:     c.VODID,
			Content:   c.Content,
			CreatedAt: c.CreatedAt,
		}
	}

	return responses, total, nil
}

func (s *VODService) toResponse(vod *models.VOD) *VODResponse {
	return &VODResponse{
		ID:          vod.ID,
		UserID:      vod.UserID,
		StreamID:    vod.StreamID,
		Title:       vod.Title,
		Description: vod.Description,
		VideoURL:    vod.VideoURL,
		Thumbnail:   vod.Thumbnail,
		Duration:    vod.Duration,
		ViewCount:   vod.ViewCount,
		IsPublished: vod.IsPublished,
		CreatedAt:   vod.CreatedAt,
	}
}
