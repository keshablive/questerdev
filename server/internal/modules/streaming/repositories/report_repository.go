package repositories

import (
	"context"
	"quester/internal/modules/streaming/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ReportRepository handles report data access
type ReportRepository struct {
	db *gorm.DB
}

// NewReportRepository creates a new report repository
func NewReportRepository(db *gorm.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

// Create creates a new report
func (r *ReportRepository) Create(ctx context.Context, report *models.Report) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(report).Error
}

// FindByID finds a report by ID
func (r *ReportRepository) FindByID(ctx context.Context, tenantID, reportID uuid.UUID) (*models.Report, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var report models.Report
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, reportID).
		First(&report).Error
	return &report, err
}

// Update updates a report
func (r *ReportRepository) Update(ctx context.Context, tenantID uuid.UUID, report *models.Report) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, report.ID).
		Save(report).Error
}

// ListByStatus returns reports by status for admin
func (r *ReportRepository) ListByStatus(ctx context.Context, tenantID uuid.UUID, status string, page, pageSize int) ([]models.Report, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var reports []models.Report
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.Report{}).
		Where("tenant_id = ? AND status = ?", tenantID, status).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND status = ?", tenantID, status).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&reports).Error

	return reports, total, err
}
