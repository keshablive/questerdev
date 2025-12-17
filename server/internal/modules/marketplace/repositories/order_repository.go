package repositories

import (
	"context"
	"quester/internal/shared/database"

	"quester/internal/modules/marketplace/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// OrderRepository handles order data access
type OrderRepository struct {
	db *gorm.DB
}

// NewOrderRepository creates a new order repository
func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// Create creates a new order with items
func (r *OrderRepository) Create(ctx context.Context, order *models.Order) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(order).Error
}

// FindByID finds an order by ID
func (r *OrderRepository) FindByID(ctx context.Context, tenantID, orderID uuid.UUID) (*models.Order, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var order models.Order
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, orderID).
		Preload("Items").
		First(&order).Error
	return &order, err
}

// Update updates an order
func (r *OrderRepository) Update(ctx context.Context, tenantID uuid.UUID, order *models.Order) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, order.ID).
		Save(order).Error
}

// ListByBuyer returns orders by buyer
func (r *OrderRepository) ListByBuyer(ctx context.Context, tenantID, buyerID uuid.UUID, page, pageSize int) ([]models.Order, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var orders []models.Order
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.Order{}).
		Where("tenant_id = ? AND buyer_id = ?", tenantID, buyerID).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND buyer_id = ?", tenantID, buyerID).
		Preload("Items").
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&orders).Error

	return orders, total, err
}

// ListBySeller returns orders containing products from a seller
func (r *OrderRepository) ListBySeller(ctx context.Context, tenantID, sellerID uuid.UUID, page, pageSize int) ([]models.Order, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var orders []models.Order
	var total int64

	offset := (page - 1) * pageSize

	// Find orders that have items from this seller
	subquery := db.Model(&models.OrderItem{}).
		Select("order_id").
		Where("tenant_id = ? AND seller_id = ?", tenantID, sellerID)

	db.WithContext(ctx).Model(&models.Order{}).
		Where("tenant_id = ? AND id IN (?)", tenantID, subquery).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id IN (?)", tenantID, subquery).
		Preload("Items", "seller_id = ?", sellerID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&orders).Error

	return orders, total, err
}

// UpdateStatus updates order status
func (r *OrderRepository) UpdateStatus(ctx context.Context, tenantID, orderID uuid.UUID, status models.OrderStatus) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Model(&models.Order{}).
		Where("tenant_id = ? AND id = ?", tenantID, orderID).
		Update("status", status).Error
}

// UpdatePaymentID updates payment ID
func (r *OrderRepository) UpdatePaymentID(ctx context.Context, tenantID, orderID uuid.UUID, paymentID string) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Model(&models.Order{}).
		Where("tenant_id = ? AND id = ?", tenantID, orderID).
		Update("payment_id", paymentID).Error
}
