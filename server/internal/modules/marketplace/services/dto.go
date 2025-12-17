package services

import (
	"time"

	"github.com/google/uuid"
)

// ========================================
// Product DTOs
// ========================================

// CreateProductInput is the input for creating a product
type CreateProductInput struct {
	Title       string   `json:"title" validate:"required,min=1,max=255"`
	Description string   `json:"description,omitempty" validate:"max=5000"`
	ProductType string   `json:"product_type" validate:"required,oneof=physical digital"`
	Price       int      `json:"price" validate:"required,min=1"`
	Category    string   `json:"category,omitempty"`
	Images      []string `json:"images,omitempty"`
	Stock       int      `json:"stock" validate:"min=0"`
	DownloadURL string   `json:"download_url,omitempty"`
}

// UpdateProductInput is the input for updating a product
type UpdateProductInput struct {
	Title       *string  `json:"title,omitempty"`
	Description *string  `json:"description,omitempty"`
	Price       *int     `json:"price,omitempty"`
	Category    *string  `json:"category,omitempty"`
	Images      []string `json:"images,omitempty"`
	Stock       *int     `json:"stock,omitempty"`
	DownloadURL *string  `json:"download_url,omitempty"`
	IsActive    *bool    `json:"is_active,omitempty"`
}

// ProductResponse is the product response
type ProductResponse struct {
	ID          uuid.UUID `json:"id"`
	SellerID    uuid.UUID `json:"seller_id"`
	SellerName  string    `json:"seller_name,omitempty"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	ProductType string    `json:"product_type"`
	Price       int       `json:"price"`
	Currency    string    `json:"currency"`
	Category    string    `json:"category"`
	Images      []string  `json:"images"`
	Stock       int       `json:"stock"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

// ========================================
// Order DTOs
// ========================================

// CreateOrderInput creates order from cart
type CreateOrderInput struct {
	Address Address `json:"address" validate:"required"`
}

// Address for shipping
type Address struct {
	Name    string `json:"name" validate:"required"`
	Line1   string `json:"line1" validate:"required"`
	Line2   string `json:"line2,omitempty"`
	City    string `json:"city" validate:"required"`
	State   string `json:"state" validate:"required"`
	Zip     string `json:"zip" validate:"required"`
	Country string `json:"country" validate:"required"`
	Phone   string `json:"phone" validate:"required"`
}

// OrderResponse is the order response
type OrderResponse struct {
	ID          uuid.UUID           `json:"id"`
	BuyerID     uuid.UUID           `json:"buyer_id"`
	TotalAmount int                 `json:"total_amount"`
	Status      string              `json:"status"`
	PaymentID   string              `json:"payment_id,omitempty"`
	Address     Address             `json:"address"`
	Items       []OrderItemResponse `json:"items"`
	CreatedAt   time.Time           `json:"created_at"`
}

// OrderItemResponse is the order item response
type OrderItemResponse struct {
	ProductID   uuid.UUID `json:"product_id"`
	ProductName string    `json:"product_name,omitempty"`
	SellerID    uuid.UUID `json:"seller_id"`
	Quantity    int       `json:"quantity"`
	UnitPrice   int       `json:"unit_price"`
}

// ========================================
// Cart DTOs
// ========================================

// AddToCartInput adds item to cart
type AddToCartInput struct {
	ProductID uuid.UUID `json:"product_id" validate:"required"`
	Quantity  int       `json:"quantity" validate:"required,min=1"`
}

// UpdateCartItemInput updates cart item quantity
type UpdateCartItemInput struct {
	Quantity int `json:"quantity" validate:"required,min=1"`
}

// CartResponse is the cart response
type CartResponse struct {
	ID         uuid.UUID          `json:"id"`
	Items      []CartItemResponse `json:"items"`
	TotalItems int                `json:"total_items"`
	TotalPrice int                `json:"total_price"`
}

// CartItemResponse is the cart item response
type CartItemResponse struct {
	ProductID   uuid.UUID `json:"product_id"`
	ProductName string    `json:"product_name"`
	UnitPrice   int       `json:"unit_price"`
	Quantity    int       `json:"quantity"`
	Subtotal    int       `json:"subtotal"`
	Image       string    `json:"image,omitempty"`
}

// ========================================
// Listing DTOs
// ========================================

// CreateListingInput creates a listing
type CreateListingInput struct {
	Title       string            `json:"title" validate:"required,min=1,max=255"`
	Description string            `json:"description,omitempty" validate:"max=5000"`
	Type        string            `json:"type" validate:"required,oneof=property classified"`
	Category    string            `json:"category,omitempty"`
	Price       int               `json:"price" validate:"min=0"`
	Latitude    float64           `json:"latitude" validate:"required"`
	Longitude   float64           `json:"longitude" validate:"required"`
	Address     string            `json:"address,omitempty"`
	Images      []string          `json:"images,omitempty"`
	Attributes  map[string]string `json:"attributes,omitempty"`
}

// UpdateListingInput updates a listing
type UpdateListingInput struct {
	Title       *string           `json:"title,omitempty"`
	Description *string           `json:"description,omitempty"`
	Category    *string           `json:"category,omitempty"`
	Price       *int              `json:"price,omitempty"`
	Latitude    *float64          `json:"latitude,omitempty"`
	Longitude   *float64          `json:"longitude,omitempty"`
	Address     *string           `json:"address,omitempty"`
	Images      []string          `json:"images,omitempty"`
	Attributes  map[string]string `json:"attributes,omitempty"`
	IsActive    *bool             `json:"is_active,omitempty"`
}

// ListingResponse is the listing response
type ListingResponse struct {
	ID          uuid.UUID         `json:"id"`
	UserID      uuid.UUID         `json:"user_id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Type        string            `json:"type"`
	Category    string            `json:"category"`
	Price       int               `json:"price"`
	Latitude    float64           `json:"latitude"`
	Longitude   float64           `json:"longitude"`
	Address     string            `json:"address"`
	Images      []string          `json:"images"`
	Attributes  map[string]string `json:"attributes"`
	IsActive    bool              `json:"is_active"`
	CreatedAt   time.Time         `json:"created_at"`
}

// NearbySearchInput for geolocation search
type NearbySearchInput struct {
	Latitude  float64 `json:"latitude" validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
	RadiusKm  float64 `json:"radius_km" validate:"required,min=1,max=100"`
	Type      string  `json:"type,omitempty"`
}

// ========================================
// Payment DTOs
// ========================================

// PaymentOrderResponse for Razorpay order creation
type PaymentOrderResponse struct {
	OrderID       uuid.UUID `json:"order_id"`
	RazorpayOrder string    `json:"razorpay_order_id"`
	Amount        int       `json:"amount"`
	Currency      string    `json:"currency"`
}

// VerifyPaymentInput for payment verification
type VerifyPaymentInput struct {
	OrderID           uuid.UUID `json:"order_id" validate:"required"`
	RazorpayPaymentID string    `json:"razorpay_payment_id" validate:"required"`
	RazorpayOrderID   string    `json:"razorpay_order_id" validate:"required"`
	RazorpaySignature string    `json:"razorpay_signature" validate:"required"`
}
