package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"time"

	"quester/internal/modules/streaming/models"
	"quester/internal/shared/database"
	"quester/internal/shared/events"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// StreamService handles stream business logic
type StreamService struct {
	streamRepo   StreamRepository
	streamerRepo StreamerRepository
	progressRepo ProgressRepository
	eventBus     *events.EventBus
	tm           database.TransactionManager
}

// NewStreamService creates a new stream service
func NewStreamService(
	streamRepo StreamRepository,
	streamerRepo StreamerRepository,
	progressRepo ProgressRepository,
	eventBus *events.EventBus,
	tm database.TransactionManager,
) *StreamService {
	return &StreamService{
		streamRepo:   streamRepo,
		streamerRepo: streamerRepo,
		progressRepo: progressRepo,
		eventBus:     eventBus,
		tm:           tm,
	}
}

// ApplyStreamer applies to become a streamer
func (s *StreamService) ApplyStreamer(ctx context.Context, tenantID, userID uuid.UUID, input *ApplyStreamerInput) (*StreamerResponse, error) {
	var streamer *models.Streamer

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		streamer = &models.Streamer{
			TenantID: tenantID,
			UserID:   userID,
			Status:   models.StreamerPending,
			Bio:      input.Bio,
		}

		if err := s.streamerRepo.Create(ctx, streamer); err != nil {
			return fmt.Errorf("failed to apply: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &StreamerResponse{
		UserID:    userID,
		Status:    string(models.StreamerPending),
		Bio:       input.Bio,
		CreatedAt: streamer.CreatedAt,
	}, nil
}

// GetStreamerStatus returns streamer status
func (s *StreamService) GetStreamerStatus(ctx context.Context, tenantID, userID uuid.UUID) (*StreamerResponse, error) {
	streamer, err := s.streamerRepo.FindByUserID(ctx, tenantID, userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // Not applied
		}
		return nil, err
	}

	return &StreamerResponse{
		UserID:    streamer.UserID,
		Status:    string(streamer.Status),
		Bio:       streamer.Bio,
		CreatedAt: streamer.CreatedAt,
	}, nil
}

// Create creates a new stream
func (s *StreamService) Create(ctx context.Context, tenantID, userID uuid.UUID, input *CreateStreamInput) (*StreamerStreamResponse, error) {
	// Verify user is approved streamer
	isApproved, err := s.streamerRepo.IsApproved(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check streamer status: %w", err)
	}
	if !isApproved {
		return nil, models.ErrNotApprovedStreamer
	}

	// Generate stream key
	var stream *models.Stream
	streamKey := generateStreamKey()
	rtmpURL := fmt.Sprintf("%s/%s", getRTMPServer(), streamKey)

	err = s.tm.Do(ctx, func(ctx context.Context) error {
		status := models.StreamStatusIdle
		if input.ScheduledAt != nil {
			status = models.StreamStatusScheduled
		}

		stream = &models.Stream{
			TenantID:    tenantID,
			UserID:      userID,
			Title:       input.Title,
			Description: input.Description,
			Thumbnail:   input.Thumbnail,
			StreamKey:   streamKey,
			RTMPUrl:     rtmpURL,
			Status:      status,
			ScheduledAt: input.ScheduledAt,
		}

		if err := s.streamRepo.Create(ctx, stream); err != nil {
			return fmt.Errorf("failed to create stream: %w", err)
		}

		// Publish event if scheduled (for follower notifications)
		if input.ScheduledAt != nil && s.eventBus != nil {
			s.eventBus.Publish(ctx, events.EventStreamScheduled, tenantID, map[string]interface{}{
				"user_id":      userID.String(),
				"stream_id":    stream.ID.String(),
				"title":        input.Title,
				"scheduled_at": input.ScheduledAt.Format(time.RFC3339),
			})
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &StreamerStreamResponse{
		StreamResponse: StreamResponse{
			ID:          stream.ID,
			UserID:      userID,
			Title:       stream.Title,
			Description: stream.Description,
			Thumbnail:   stream.Thumbnail,
			Status:      string(stream.Status),
			ScheduledAt: stream.ScheduledAt,
			CreatedAt:   stream.CreatedAt,
		},
		StreamKey: streamKey,
		RTMPUrl:   rtmpURL,
	}, nil
}

// GetByID returns a stream by ID
func (s *StreamService) GetByID(ctx context.Context, tenantID, streamID uuid.UUID) (*StreamResponse, error) {
	stream, err := s.streamRepo.FindByID(ctx, tenantID, streamID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrStreamNotFound
		}
		return nil, err
	}

	return s.toResponse(stream), nil
}

// ListLive returns live streams
func (s *StreamService) ListLive(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]StreamResponse, int64, error) {
	streams, total, err := s.streamRepo.ListLive(ctx, tenantID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]StreamResponse, len(streams))
	for i, stream := range streams {
		responses[i] = *s.toResponse(&stream)
	}

	return responses, total, nil
}

// ListScheduled returns scheduled streams
func (s *StreamService) ListScheduled(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]StreamResponse, int64, error) {
	streams, total, err := s.streamRepo.ListScheduled(ctx, tenantID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]StreamResponse, len(streams))
	for i, stream := range streams {
		responses[i] = *s.toResponse(&stream)
	}

	return responses, total, nil
}

// StartStream starts a stream (called by RTMP server webhook)
func (s *StreamService) StartStream(ctx context.Context, streamKey string) error {
	stream, err := s.streamRepo.FindByStreamKey(ctx, streamKey)
	if err != nil {
		return models.ErrStreamNotFound
	}

	if stream.Status == models.StreamStatusLive {
		return models.ErrStreamAlreadyLive
	}

	return s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.streamRepo.StartStream(ctx, stream.TenantID, stream.ID); err != nil {
			return fmt.Errorf("failed to start stream: %w", err)
		}

		// Publish event for XP
		if s.eventBus != nil {
			s.eventBus.Publish(ctx, events.EventStreamStarted, stream.TenantID, map[string]interface{}{
				"user_id":   stream.UserID.String(),
				"stream_id": stream.ID.String(),
				"title":     stream.Title,
			})
		}
		return nil
	})
}

// EndStream ends a stream
func (s *StreamService) EndStream(ctx context.Context, tenantID, streamID, userID uuid.UUID) error {
	stream, err := s.streamRepo.FindByID(ctx, tenantID, streamID)
	if err != nil {
		return models.ErrStreamNotFound
	}

	if stream.UserID != userID {
		return fmt.Errorf("unauthorized")
	}

	if stream.Status != models.StreamStatusLive {
		return models.ErrStreamNotLive
	}

	return s.tm.Do(ctx, func(ctx context.Context) error {
		return s.streamRepo.EndStream(ctx, tenantID, streamID)
	})
}

func (s *StreamService) toResponse(stream *models.Stream) *StreamResponse {
	return &StreamResponse{
		ID:          stream.ID,
		UserID:      stream.UserID,
		Title:       stream.Title,
		Description: stream.Description,
		Thumbnail:   stream.Thumbnail,
		Status:      string(stream.Status),
		ViewerCount: stream.ViewerCount,
		HLSUrl:      stream.HLSUrl,
		ChatRoomID:  stream.ChatRoomID,
		ScheduledAt: stream.ScheduledAt,
		StartedAt:   stream.StartedAt,
		CreatedAt:   stream.CreatedAt,
	}
}

func generateStreamKey() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func getRTMPServer() string {
	rtmp := os.Getenv("RTMP_SERVER_URL")
	if rtmp == "" {
		return "rtmp://localhost/live"
	}
	return rtmp
}

// SendHeartbeat records watch progress and emits event
func (s *StreamService) SendHeartbeat(ctx context.Context, tenantID, userID, streamID uuid.UUID) error {
	// 1. Verify stream exists
	_, err := s.streamRepo.FindByID(ctx, tenantID, streamID)
	if err != nil {
		return err
	}

	return s.tm.Do(ctx, func(ctx context.Context) error {
		// 2. Get or create progress
		// We use "stream" as target type for live streams
		progress, err := s.progressRepo.FindByUserAndTarget(ctx, tenantID, userID, streamID, models.TargetTypeStream)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				progress = &models.WatchProgress{
					TenantID:   tenantID,
					UserID:     userID,
					TargetType: models.TargetTypeStream,
					TargetID:   streamID,
				}
			} else {
				return err
			}
		}

		// 3. Update progress (assume 1 minute heartbeat)
		progress.WatchedMins++
		progress.LastPosition = 0 // Live stream has no position usually, or we could accept it from input if needed

		if err := s.progressRepo.Upsert(ctx, progress); err != nil {
			return fmt.Errorf("failed to update progress: %w", err)
		}

		// 4. Emit event for Gamification
		// We emit every minute, Gamification service should decide if it awards XP based on rules/caps.
		if s.eventBus != nil {
			s.eventBus.Publish(ctx, events.EventStreamHeartbeat, tenantID, map[string]interface{}{
				"user_id":      userID.String(),
				"stream_id":    streamID.String(),
				"watched_mins": progress.WatchedMins,
			})
		}
		return nil
	})
}
