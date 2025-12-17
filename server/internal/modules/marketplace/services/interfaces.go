package services

import (
	"context"
	"quester/internal/modules/marketplace/models"

	"github.com/google/uuid"
)

// ProductRepository interface
type ProductRepository interface {
	Create(ctx context.Context, product *models.Product) error
	FindByID(ctx context.Context, tenantID, productID uuid.UUID) (*models.Product, error)
	Update(ctx context.Context, tenantID uuid.UUID, product *models.Product) error
	Delete(ctx context.Context, tenantID, productID uuid.UUID) error
	List(ctx context.Context, tenantID uuid.UUID, category string, page, pageSize int) ([]models.Product, int64, error)
	ListBySeller(ctx context.Context, tenantID, sellerID uuid.UUID, page, pageSize int) ([]models.Product, int64, error)
	DecrementStock(ctx context.Context, tenantID, productID uuid.UUID, quantity int) error
	Search(ctx context.Context, tenantID uuid.UUID, query string, page, pageSize int) ([]models.Product, int64, error)
}

// ListingRepository interface
type ListingRepository interface {
	Create(ctx context.Context, listing *models.Listing) error
	FindByID(ctx context.Context, tenantID, listingID uuid.UUID) (*models.Listing, error)
	Update(ctx context.Context, tenantID uuid.UUID, listing *models.Listing) error
	Delete(ctx context.Context, tenantID, listingID uuid.UUID) error
	List(ctx context.Context, tenantID uuid.UUID, listingType, category string, page, pageSize int) ([]models.Listing, int64, error)
	ListByUser(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.Listing, int64, error)
	SearchNearby(ctx context.Context, tenantID uuid.UUID, lat, lng, radiusKm float64, listingType string, page, pageSize int) ([]models.Listing, int64, error)
}

// CartRepository interface
type CartRepository interface {
	FindOrCreate(ctx context.Context, tenantID, userID uuid.UUID) (*models.Cart, error)
	GetWithItems(ctx context.Context, tenantID, userID uuid.UUID) (*models.Cart, error)
	AddItem(ctx context.Context, item *models.CartItem) error
	UpdateItemQuantity(ctx context.Context, tenantID, cartID, productID uuid.UUID, quantity int) error
	RemoveItem(ctx context.Context, tenantID, cartID, productID uuid.UUID) error
	ClearCart(ctx context.Context, tenantID, cartID uuid.UUID) error
	FindItem(ctx context.Context, tenantID, cartID, productID uuid.UUID) (*models.CartItem, error)
}

// OrderRepository interface
type OrderRepository interface {
	Create(ctx context.Context, order *models.Order) error
	FindByID(ctx context.Context, tenantID, orderID uuid.UUID) (*models.Order, error)
	Update(ctx context.Context, tenantID uuid.UUID, order *models.Order) error
	ListByBuyer(ctx context.Context, tenantID, buyerID uuid.UUID, page, pageSize int) ([]models.Order, int64, error)
	ListBySeller(ctx context.Context, tenantID, sellerID uuid.UUID, page, pageSize int) ([]models.Order, int64, error)
	UpdateStatus(ctx context.Context, tenantID, orderID uuid.UUID, status models.OrderStatus) error
	UpdatePaymentID(ctx context.Context, tenantID, orderID uuid.UUID, paymentID string) error
}
