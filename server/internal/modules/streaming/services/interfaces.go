package services

import (
	"context"

	"quester/internal/modules/streaming/models"

	"github.com/google/uuid"
)

type StreamRepository interface {
	Create(ctx context.Context, stream *models.Stream) error
	FindByID(ctx context.Context, tenantID, streamID uuid.UUID) (*models.Stream, error)
	Update(ctx context.Context, tenantID uuid.UUID, stream *models.Stream) error
	Delete(ctx context.Context, tenantID, streamID uuid.UUID) error
	ListLive(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.Stream, int64, error)
	ListScheduled(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.Stream, int64, error)
	ListByUser(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.Stream, int64, error)
	StartStream(ctx context.Context, tenantID, streamID uuid.UUID) error
	EndStream(ctx context.Context, tenantID, streamID uuid.UUID) error
	UpdateViewerCount(ctx context.Context, tenantID, streamID uuid.UUID, count int) error
	FindByStreamKey(ctx context.Context, streamKey string) (*models.Stream, error)
}

type StreamerRepository interface {
	Create(ctx context.Context, streamer *models.Streamer) error
	FindByUserID(ctx context.Context, tenantID, userID uuid.UUID) (*models.Streamer, error)
	IsApproved(ctx context.Context, tenantID, userID uuid.UUID) (bool, error)
	Approve(ctx context.Context, tenantID, userID uuid.UUID) error
	Reject(ctx context.Context, tenantID, userID uuid.UUID) error
	ListPending(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.Streamer, int64, error)
}

type VODRepository interface {
	Create(ctx context.Context, vod *models.VOD) error
	FindByID(ctx context.Context, tenantID, vodID uuid.UUID) (*models.VOD, error)
	Update(ctx context.Context, tenantID uuid.UUID, vod *models.VOD) error
	Delete(ctx context.Context, tenantID, vodID uuid.UUID) error
	List(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.VOD, int64, error)
	ListByUser(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.VOD, int64, error)
	IncrementViewCount(ctx context.Context, tenantID, vodID uuid.UUID) error
}

type CommentRepository interface {
	Create(ctx context.Context, comment *models.Comment) error
	FindByID(ctx context.Context, tenantID, commentID uuid.UUID) (*models.Comment, error)
	Update(ctx context.Context, tenantID uuid.UUID, comment *models.Comment) error
	Delete(ctx context.Context, tenantID, commentID uuid.UUID) error
	ListByVOD(ctx context.Context, tenantID, vodID uuid.UUID, page, pageSize int) ([]models.Comment, int64, error)
}

type ReportRepository interface {
	Create(ctx context.Context, report *models.Report) error
	FindByID(ctx context.Context, tenantID, reportID uuid.UUID) (*models.Report, error)
	Update(ctx context.Context, tenantID uuid.UUID, report *models.Report) error
	ListByStatus(ctx context.Context, tenantID uuid.UUID, status string, page, pageSize int) ([]models.Report, int64, error)
}

type ProgressRepository interface {
	FindByUserAndTarget(ctx context.Context, tenantID, userID, targetID uuid.UUID, targetType string) (*models.WatchProgress, error)
	Upsert(ctx context.Context, progress *models.WatchProgress) error
}
