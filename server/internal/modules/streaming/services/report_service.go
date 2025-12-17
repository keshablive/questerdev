package services

import (
	"context"
	"fmt"
	"time"

	"quester/internal/modules/streaming/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
)

// ReportService handles report business logic
type ReportService struct {
	reportRepo ReportRepository
	tm         database.TransactionManager
}

// NewReportService creates a new report service
func NewReportService(reportRepo ReportRepository, tm database.TransactionManager) *ReportService {
	return &ReportService{
		reportRepo: reportRepo,
		tm:         tm,
	}
}

// CreateReportInput input for creating a report
type CreateReportInput struct {
	TargetID    uuid.UUID `json:"target_id" validate:"required"`
	TargetType  string    `json:"target_type" validate:"required,oneof=stream vod comment"`
	Reason      string    `json:"reason" validate:"required"`
	Description string    `json:"description"`
}

// ReportResponse response for report
type ReportResponse struct {
	ID         uuid.UUID `json:"id"`
	ReporterID uuid.UUID `json:"reporter_id"`
	TargetID   uuid.UUID `json:"target_id"`
	TargetType string    `json:"target_type"`
	Reason     string    `json:"reason"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// CreateReport creates a new report
func (s *ReportService) CreateReport(ctx context.Context, tenantID, userID uuid.UUID, input *CreateReportInput) (*ReportResponse, error) {
	var report *models.Report

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		report = &models.Report{
			TenantID:    tenantID,
			ReporterID:  userID,
			TargetID:    input.TargetID,
			TargetType:  input.TargetType,
			Reason:      input.Reason,
			Description: input.Description,
			Status:      "pending",
		}

		if err := s.reportRepo.Create(ctx, report); err != nil {
			return fmt.Errorf("failed to create report: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &ReportResponse{
		ID:         report.ID,
		ReporterID: report.ReporterID,
		TargetID:   report.TargetID,
		TargetType: report.TargetType,
		Reason:     report.Reason,
		Status:     report.Status,
		CreatedAt:  report.CreatedAt,
	}, nil
}
