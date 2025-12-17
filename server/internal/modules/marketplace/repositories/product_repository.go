package repositories

import (
	"context"
	"quester/internal/shared/database"

	"quester/internal/modules/marketplace/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ProductRepository handles product data access
type ProductRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a new product repository
func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// Create creates a new product
func (r *ProductRepository) Create(ctx context.Context, product *models.Product) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(product).Error
}

// FindByID finds a product by ID
func (r *ProductRepository) FindByID(ctx context.Context, tenantID, productID uuid.UUID) (*models.Product, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var product models.Product
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ? AND is_active = true", tenantID, productID).
		First(&product).Error
	return &product, err
}

// Update updates a product
func (r *ProductRepository) Update(ctx context.Context, tenantID uuid.UUID, product *models.Product) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, product.ID).
		Save(product).Error
}

// Delete soft deletes a product
func (r *ProductRepository) Delete(ctx context.Context, tenantID, productID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, productID).
		Delete(&models.Product{}).Error
}

// List returns active products
func (r *ProductRepository) List(ctx context.Context, tenantID uuid.UUID, category string, page, pageSize int) ([]models.Product, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var products []models.Product
	var total int64

	offset := (page - 1) * pageSize
	query := db.WithContext(ctx).Model(&models.Product{}).
		Where("tenant_id = ? AND is_active = true", tenantID)

	if category != "" {
		query = query.Where("category = ?", category)
	}

	query.Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND is_active = true", tenantID).
		Where(func(db *gorm.DB) *gorm.DB {
			if category != "" {
				return db.Where("category = ?", category)
			}
			return db
		}(r.db)).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&products).Error

	return products, total, err
}

// ListBySeller returns products by seller
func (r *ProductRepository) ListBySeller(ctx context.Context, tenantID, sellerID uuid.UUID, page, pageSize int) ([]models.Product, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var products []models.Product
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.Product{}).
		Where("tenant_id = ? AND seller_id = ?", tenantID, sellerID).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND seller_id = ?", tenantID, sellerID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&products).Error

	return products, total, err
}

// DecrementStock decrements product stock
func (r *ProductRepository) DecrementStock(ctx context.Context, tenantID, productID uuid.UUID, quantity int) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Model(&models.Product{}).
		Where("tenant_id = ? AND id = ? AND stock >= ?", tenantID, productID, quantity).
		UpdateColumn("stock", gorm.Expr("stock - ?", quantity)).Error
}

// Search searches products by title
func (r *ProductRepository) Search(ctx context.Context, tenantID uuid.UUID, query string, page, pageSize int) ([]models.Product, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var products []models.Product
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.Product{}).
		Where("tenant_id = ? AND is_active = true AND title ILIKE ?", tenantID, "%"+query+"%").
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND is_active = true AND title ILIKE ?", tenantID, "%"+query+"%").
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&products).Error

	return products, total, err
}
