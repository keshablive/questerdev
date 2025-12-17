package repositories

import (
	"context"
	"quester/internal/shared/database"

	"quester/internal/modules/marketplace/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CartRepository handles cart data access
type CartRepository struct {
	db *gorm.DB
}

// NewCartRepository creates a new cart repository
func NewCartRepository(db *gorm.DB) *CartRepository {
	return &CartRepository{db: db}
}

// FindOrCreate finds or creates a cart for user
func (r *CartRepository) FindOrCreate(ctx context.Context, tenantID, userID uuid.UUID) (*models.Cart, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var cart models.Cart
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Preload("Items.Product").
		FirstOrCreate(&cart, models.Cart{
			TenantID: tenantID,
			UserID:   userID,
		}).Error
	return &cart, err
}

// GetWithItems returns cart with items and products
func (r *CartRepository) GetWithItems(ctx context.Context, tenantID, userID uuid.UUID) (*models.Cart, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var cart models.Cart
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Preload("Items.Product").
		First(&cart).Error
	return &cart, err
}

// AddItem adds an item to cart
func (r *CartRepository) AddItem(ctx context.Context, item *models.CartItem) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(item).Error
}

// UpdateItemQuantity updates item quantity
func (r *CartRepository) UpdateItemQuantity(ctx context.Context, tenantID, cartID, productID uuid.UUID, quantity int) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Model(&models.CartItem{}).
		Where("tenant_id = ? AND cart_id = ? AND product_id = ?", tenantID, cartID, productID).
		Update("quantity", quantity).Error
}

// RemoveItem removes an item from cart
func (r *CartRepository) RemoveItem(ctx context.Context, tenantID, cartID, productID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND cart_id = ? AND product_id = ?", tenantID, cartID, productID).
		Delete(&models.CartItem{}).Error
}

// ClearCart removes all items from cart
func (r *CartRepository) ClearCart(ctx context.Context, tenantID, cartID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND cart_id = ?", tenantID, cartID).
		Delete(&models.CartItem{}).Error
}

// FindItem finds a specific cart item
func (r *CartRepository) FindItem(ctx context.Context, tenantID, cartID, productID uuid.UUID) (*models.CartItem, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var item models.CartItem
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND cart_id = ? AND product_id = ?", tenantID, cartID, productID).
		First(&item).Error
	return &item, err
}
