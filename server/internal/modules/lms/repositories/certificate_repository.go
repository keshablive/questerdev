package repositories

import (
	"context"

	"quester/internal/modules/lms/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CertificateRepository handles certificate data access
type CertificateRepository struct {
	db *gorm.DB
}

// NewCertificateRepository creates a new certificate repository
func NewCertificateRepository(db *gorm.DB) *CertificateRepository {
	return &CertificateRepository{db: db}
}

// Create creates a new certificate
func (r *CertificateRepository) Create(ctx context.Context, certificate *models.Certificate) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(certificate).Error
}

// FindByID finds a certificate by ID (no tenant filter for public access)
func (r *CertificateRepository) FindByID(ctx context.Context, certificateID uuid.UUID) (*models.Certificate, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var certificate models.Certificate
	err := db.WithContext(ctx).
		Where("id = ?", certificateID).
		First(&certificate).Error
	if err != nil {
		return nil, err
	}
	return &certificate, nil
}

// FindByIDWithTenant finds a certificate by ID and tenant
func (r *CertificateRepository) FindByIDWithTenant(ctx context.Context, tenantID, certificateID uuid.UUID) (*models.Certificate, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var certificate models.Certificate
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, certificateID).
		First(&certificate).Error
	if err != nil {
		return nil, err
	}
	return &certificate, nil
}

// FindByUser returns all certificates for a user
func (r *CertificateRepository) FindByUser(ctx context.Context, tenantID, userID uuid.UUID) ([]models.Certificate, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var certificates []models.Certificate
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Order("issued_at DESC").
		Find(&certificates).Error
	return certificates, err
}

// FindByUserAndCourse finds a certificate for a user and course
func (r *CertificateRepository) FindByUserAndCourse(ctx context.Context, tenantID, userID, courseID uuid.UUID) (*models.Certificate, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var certificate models.Certificate
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ? AND course_id = ?", tenantID, userID, courseID).
		First(&certificate).Error
	if err != nil {
		return nil, err
	}
	return &certificate, nil
}

// Exists checks if a certificate exists for user and course
func (r *CertificateRepository) Exists(ctx context.Context, tenantID, userID, courseID uuid.UUID) (bool, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).
		Model(&models.Certificate{}).
		Where("tenant_id = ? AND user_id = ? AND course_id = ?", tenantID, userID, courseID).
		Count(&count).Error
	return count > 0, err
}

// UpdatePDF updates the PDF URL
func (r *CertificateRepository) UpdatePDF(ctx context.Context, tenantID, certificateID uuid.UUID, pdfURL string) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Model(&models.Certificate{}).
		Where("tenant_id = ? AND id = ?", tenantID, certificateID).
		Update("cert_pdf", pdfURL).Error
}
