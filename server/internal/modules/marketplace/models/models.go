package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Domain errors
var (
	ErrProductNotFound     = errors.New("product not found")
	ErrOrderNotFound       = errors.New("order not found")
	ErrListingNotFound     = errors.New("listing not found")
	ErrCartNotFound        = errors.New("cart not found")
	ErrInsufficientStock   = errors.New("insufficient stock")
	ErrNotSeller           = errors.New("user is not an authorized seller")
	ErrCannotBuyOwnProduct = errors.New("cannot buy your own product")
)

// ProductType represents physical or digital
type ProductType string

const (
	ProductTypePhysical ProductType = "physical"
	ProductTypeDigital  ProductType = "digital"
)

// Product represents a marketplace product
type Product struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	SellerID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"seller_id"`
	Title       string         `gorm:"type:varchar(255);not null" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	ProductType ProductType    `gorm:"type:varchar(20);default:'physical'" json:"product_type"`
	Price       int            `gorm:"not null" json:"price"` // in cents
	Currency    string         `gorm:"type:varchar(3);default:'INR'" json:"currency"`
	Category    string         `gorm:"type:varchar(100)" json:"category"`
	Images      string         `gorm:"type:jsonb" json:"images"` // JSON array
	Stock       int            `gorm:"default:0" json:"stock"`
	DownloadURL string         `gorm:"type:varchar(500)" json:"download_url,omitempty"` // For digital
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// OrderStatus represents order status
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusShipped   OrderStatus = "shipped"
	OrderStatusDelivered OrderStatus = "delivered"
	OrderStatusCancelled OrderStatus = "cancelled"
	OrderStatusRefunded  OrderStatus = "refunded"
)

// Order represents a product order
type Order struct {
	ID          uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID   `gorm:"type:uuid;not null;index" json:"tenant_id"`
	BuyerID     uuid.UUID   `gorm:"type:uuid;not null;index" json:"buyer_id"`
	TotalAmount int         `gorm:"not null" json:"total_amount"` // in cents
	Status      OrderStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`
	PaymentID   string      `gorm:"type:varchar(255)" json:"payment_id,omitempty"`
	Address     string      `gorm:"type:jsonb" json:"address"`
	CreatedAt   time.Time   `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time   `gorm:"autoUpdateTime" json:"updated_at"`

	// Relationships
	Items []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
}

// OrderItem represents an item in an order
type OrderItem struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	OrderID   uuid.UUID `gorm:"type:uuid;not null;index" json:"order_id"`
	ProductID uuid.UUID `gorm:"type:uuid;not null" json:"product_id"`
	SellerID  uuid.UUID `gorm:"type:uuid;not null" json:"seller_id"`
	Quantity  int       `gorm:"default:1" json:"quantity"`
	UnitPrice int       `gorm:"not null" json:"unit_price"` // Price at purchase time
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// Cart represents a shopping cart
type Cart struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index:idx_cart_user,unique" json:"user_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relationships
	Items []CartItem `gorm:"foreignKey:CartID" json:"items,omitempty"`
}

// CartItem represents an item in a cart
type CartItem struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	CartID    uuid.UUID `gorm:"type:uuid;not null;index" json:"cart_id"`
	ProductID uuid.UUID `gorm:"type:uuid;not null;index:idx_cart_product,unique" json:"product_id"`
	Quantity  int       `gorm:"default:1" json:"quantity"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// For response
	Product *Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

// Listing represents a property/classified listing
type Listing struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	UserID      uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	Title       string         `gorm:"type:varchar(255);not null" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	Type        string         `gorm:"type:varchar(50)" json:"type"` // property, classified
	Category    string         `gorm:"type:varchar(100)" json:"category"`
	Price       int            `gorm:"default:0" json:"price"` // in cents
	Latitude    float64        `gorm:"type:decimal(10,8)" json:"latitude"`
	Longitude   float64        `gorm:"type:decimal(11,8)" json:"longitude"`
	Address     string         `gorm:"type:text" json:"address"`
	Images      string         `gorm:"type:jsonb" json:"images"`
	Attributes  string         `gorm:"type:jsonb" json:"attributes"` // Custom fields
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName sets custom table names
func (Product) TableName() string   { return "products" }
func (Order) TableName() string     { return "orders" }
func (OrderItem) TableName() string { return "order_items" }
func (Cart) TableName() string      { return "carts" }
func (CartItem) TableName() string  { return "cart_items" }
func (Listing) TableName() string   { return "listings" }

// Listing types
const (
	ListingTypeProperty   = "property"
	ListingTypeClassified = "classified"
)
