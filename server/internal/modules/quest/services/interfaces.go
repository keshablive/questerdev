package services

import (
	"context"

	"quester/internal/modules/quest/models"

	"github.com/google/uuid"
)

type QuestRepository interface {
	Create(ctx context.Context, quest *models.Quest) error
	FindByID(ctx context.Context, tenantID, questID uuid.UUID) (*models.Quest, error)
	FindPublished(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.Quest, int64, error)
	FindAll(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.Quest, int64, error)
	Update(ctx context.Context, tenantID uuid.UUID, quest *models.Quest) error
	Delete(ctx context.Context, tenantID, questID uuid.UUID) error
	CountEnrollees(ctx context.Context, tenantID, questID uuid.UUID) (int64, error)
	Publish(ctx context.Context, tenantID, questID uuid.UUID) error
	Unpublish(ctx context.Context, tenantID, questID uuid.UUID) error
}

type StepRepository interface {
	Create(ctx context.Context, step *models.Step) error
	FindByID(ctx context.Context, tenantID, stepID uuid.UUID) (*models.Step, error)
	FindByQuestID(ctx context.Context, tenantID, questID uuid.UUID) ([]models.Step, error)
	Update(ctx context.Context, tenantID uuid.UUID, step *models.Step) error
	Delete(ctx context.Context, tenantID, stepID uuid.UUID) error
	Reorder(ctx context.Context, tenantID, questID uuid.UUID, stepIDs []uuid.UUID) error
	CountByQuestID(ctx context.Context, tenantID, questID uuid.UUID) (int64, error)
	GetNextOrder(ctx context.Context, tenantID, questID uuid.UUID) (int, error)
}

type EnrollmentRepository interface {
	Create(ctx context.Context, enrollment *models.Enrollment) error
	FindByID(ctx context.Context, tenantID, enrollmentID uuid.UUID) (*models.Enrollment, error)
	FindByUserID(ctx context.Context, tenantID, userID uuid.UUID) ([]models.Enrollment, error)
	FindByQuestID(ctx context.Context, tenantID, questID uuid.UUID) ([]models.Enrollment, error)
	FindByUserAndQuest(ctx context.Context, tenantID, userID, questID uuid.UUID) (*models.Enrollment, error)
	Update(ctx context.Context, tenantID uuid.UUID, enrollment *models.Enrollment) error
	Delete(ctx context.Context, tenantID, enrollmentID uuid.UUID) error
	CountByQuestID(ctx context.Context, tenantID, questID uuid.UUID) (int64, error)
	UpdateStatus(ctx context.Context, tenantID, enrollmentID uuid.UUID, status models.EnrollmentStatus) error
}

type ProgressRepository interface {
	Create(ctx context.Context, progress *models.Progress) error
	FindByUserAndStep(ctx context.Context, tenantID, userID, stepID uuid.UUID) (*models.Progress, error)
	FindByUserAndQuest(ctx context.Context, tenantID, userID, questID uuid.UUID) ([]models.Progress, error)
	Update(ctx context.Context, tenantID uuid.UUID, progress *models.Progress) error
	CountCompleted(ctx context.Context, tenantID, userID, questID uuid.UUID) (int64, error)
	FindOrCreate(ctx context.Context, tenantID, userID, questID, stepID uuid.UUID) (*models.Progress, bool, error)
	MarkComplete(ctx context.Context, tenantID, progressID uuid.UUID) error
}
