package repositories

import (
	"context"

	"quester/internal/modules/gamification/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// XPRepository handles XP transaction data access
type XPRepository struct {
	db *gorm.DB
}

// NewXPRepository creates a new XP repository
func NewXPRepository(db *gorm.DB) *XPRepository {
	return &XPRepository{db: db}
}

// CreateTransaction logs an XP transaction
func (r *XPRepository) CreateTransaction(ctx context.Context, transaction *models.XPTransaction) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(transaction).Error
}

// FindBySourceID checks for existing transaction by source (idempotency)
func (r *XPRepository) FindBySourceID(ctx context.Context, tenantID uuid.UUID, sourceID uuid.UUID) (*models.XPTransaction, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var transaction models.XPTransaction
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND source_id = ?", tenantID, sourceID).
		First(&transaction).Error
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

// GetHistory returns paginated XP transaction history for a user
func (r *XPRepository) GetHistory(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.XPTransaction, int64, error) {
	var transactions []models.XPTransaction
	var total int64

	// Count total
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	if err := db.WithContext(ctx).
		Model(&models.XPTransaction{}).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	offset := (page - 1) * pageSize
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&transactions).Error
	if err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

// GetTotalByUser returns total XP for a user across all categories
func (r *XPRepository) GetTotalByUser(ctx context.Context, tenantID, userID uuid.UUID) (int, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var total int
	err := db.WithContext(ctx).
		Model(&models.XPTransaction{}).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error
	return total, err
}

// GetTotalByCategory returns total XP for a user in a specific category
func (r *XPRepository) GetTotalByCategory(ctx context.Context, tenantID, userID uuid.UUID, category string) (int, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var total int
	err := db.WithContext(ctx).
		Model(&models.XPTransaction{}).
		Where("tenant_id = ? AND user_id = ? AND category = ?", tenantID, userID, category).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error
	return total, err
}

// GetSummaryByCategory returns XP totals grouped by category
func (r *XPRepository) GetSummaryByCategory(ctx context.Context, tenantID, userID uuid.UUID) (map[string]int, error) {
	type categorySum struct {
		Category string
		Total    int
	}

	var results []categorySum
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	err := db.WithContext(ctx).
		Model(&models.XPTransaction{}).
		Select("category, COALESCE(SUM(amount), 0) as total").
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Group("category").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	summary := make(map[string]int)
	for _, r := range results {
		summary[r.Category] = r.Total
	}

	return summary, nil
}
