package repositories

import (
	"context"

	"quester/internal/modules/notification/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TemplateRepository handles template data access
type TemplateRepository struct {
	db *gorm.DB
}

// NewTemplateRepository creates a new template repository
func NewTemplateRepository(db *gorm.DB) *TemplateRepository {
	return &TemplateRepository{db: db}
}

// Create creates a new template
func (r *TemplateRepository) Create(ctx context.Context, template *models.Template) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(template).Error
}

// FindByID finds a template by ID
func (r *TemplateRepository) FindByID(ctx context.Context, tenantID, templateID uuid.UUID) (*models.Template, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var template models.Template
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, templateID).
		First(&template).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}

// FindByName finds a template by name
func (r *TemplateRepository) FindByName(ctx context.Context, tenantID uuid.UUID, name string) (*models.Template, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var template models.Template
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND name = ? AND is_active = ?", tenantID, name, true).
		First(&template).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}

// FindByType finds templates by notification type
func (r *TemplateRepository) FindByType(ctx context.Context, tenantID uuid.UUID, notificationType models.NotificationType) ([]models.Template, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var templates []models.Template
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND type = ? AND is_active = ?", tenantID, notificationType, true).
		Find(&templates).Error
	return templates, err
}

// FindAll returns all templates for a tenant
func (r *TemplateRepository) FindAll(ctx context.Context, tenantID uuid.UUID) ([]models.Template, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var templates []models.Template
	err := db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("name ASC").
		Find(&templates).Error
	return templates, err
}

// Update updates a template
func (r *TemplateRepository) Update(ctx context.Context, tenantID uuid.UUID, template *models.Template) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, template.ID).
		Save(template).Error
}

// Delete soft-deletes a template (sets is_active = false)
func (r *TemplateRepository) Delete(ctx context.Context, tenantID, templateID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Model(&models.Template{}).
		Where("tenant_id = ? AND id = ?", tenantID, templateID).
		Update("is_active", false).Error
}
