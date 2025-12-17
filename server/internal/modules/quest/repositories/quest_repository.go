package repositories

import (
	"context"

	"quester/internal/modules/quest/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// QuestRepository handles quest data access
type QuestRepository struct {
	db *gorm.DB
}

// NewQuestRepository creates a new quest repository
func NewQuestRepository(db *gorm.DB) *QuestRepository {
	return &QuestRepository{db: db}
}

// Create creates a new quest
// CRITICAL: TenantID must be set on the quest before calling
func (r *QuestRepository) Create(ctx context.Context, quest *models.Quest) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(quest).Error
}

// FindByID finds a quest by ID within a tenant
// CRITICAL: Always filter by TenantID
func (r *QuestRepository) FindByID(ctx context.Context, tenantID, questID uuid.UUID) (*models.Quest, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var quest models.Quest
	err := db.WithContext(ctx).
		Preload("Steps", func(db *gorm.DB) *gorm.DB {
			return db.Order("\"order\" ASC")
		}).
		Where("tenant_id = ? AND id = ?", tenantID, questID).
		First(&quest).Error
	if err != nil {
		return nil, err
	}
	return &quest, nil
}

// FindPublished finds published quests with pagination
// CRITICAL: Always filter by TenantID
func (r *QuestRepository) FindPublished(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.Quest, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var quests []models.Quest
	var total int64

	offset := (page - 1) * pageSize

	// Count total published
	if err := db.WithContext(ctx).
		Model(&models.Quest{}).
		Where("tenant_id = ? AND is_published = ? AND is_active = ?", tenantID, true, true).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	if err := db.WithContext(ctx).
		Where("tenant_id = ? AND is_published = ? AND is_active = ?", tenantID, true, true).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&quests).Error; err != nil {
		return nil, 0, err
	}

	return quests, total, nil
}

// FindAll finds all quests (including drafts) for admin view
// CRITICAL: Always filter by TenantID
func (r *QuestRepository) FindAll(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.Quest, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var quests []models.Quest
	var total int64

	offset := (page - 1) * pageSize

	// Count total
	if err := db.WithContext(ctx).
		Model(&models.Quest{}).
		Where("tenant_id = ?", tenantID).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&quests).Error; err != nil {
		return nil, 0, err
	}

	return quests, total, nil
}

// Update updates a quest
// CRITICAL: Always filter by TenantID
func (r *QuestRepository) Update(ctx context.Context, tenantID uuid.UUID, quest *models.Quest) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	result := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, quest.ID).
		Updates(quest)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Delete soft deletes a quest
// CRITICAL: Always filter by TenantID
func (r *QuestRepository) Delete(ctx context.Context, tenantID, questID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	result := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, questID).
		Delete(&models.Quest{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// CountEnrollees counts the number of enrollees for a quest
// CRITICAL: Always filter by TenantID
func (r *QuestRepository) CountEnrollees(ctx context.Context, tenantID, questID uuid.UUID) (int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).
		Model(&models.Enrollment{}).
		Where("tenant_id = ? AND quest_id = ? AND status != ?", tenantID, questID, models.EnrollmentStatusAbandoned).
		Count(&count).Error
	return count, err
}

// Publish sets a quest as published
// CRITICAL: Always filter by TenantID
func (r *QuestRepository) Publish(ctx context.Context, tenantID, questID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	result := db.WithContext(ctx).
		Model(&models.Quest{}).
		Where("tenant_id = ? AND id = ?", tenantID, questID).
		Update("is_published", true)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Unpublish sets a quest as unpublished
// CRITICAL: Always filter by TenantID
func (r *QuestRepository) Unpublish(ctx context.Context, tenantID, questID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	result := db.WithContext(ctx).
		Model(&models.Quest{}).
		Where("tenant_id = ? AND id = ?", tenantID, questID).
		Update("is_published", false)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
