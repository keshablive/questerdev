package services

import (
	"context"
	"encoding/json"
	"fmt"

	"quester/internal/modules/marketplace/models"
	"quester/internal/shared/database"
	"quester/internal/shared/events"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CartService handles shopping cart logic
type CartService struct {
	cartRepo    CartRepository
	productRepo ProductRepository
	tm          database.TransactionManager
}

// NewCartService creates a new cart service
func NewCartService(cartRepo CartRepository, productRepo ProductRepository, tm database.TransactionManager) *CartService {
	return &CartService{
		cartRepo:    cartRepo,
		productRepo: productRepo,
		tm:          tm,
	}
}

// GetCart returns user's cart
func (s *CartService) GetCart(ctx context.Context, tenantID, userID uuid.UUID) (*CartResponse, error) {
	cart, err := s.cartRepo.FindOrCreate(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}

	return s.toResponse(cart), nil
}

// AddItem adds item to cart
func (s *CartService) AddItem(ctx context.Context, tenantID, userID uuid.UUID, input *AddToCartInput) (*CartResponse, error) {
	var cart *models.Cart

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		// Verify product exists
		product, err := s.productRepo.FindByID(ctx, tenantID, input.ProductID)
		if err != nil {
			return models.ErrProductNotFound
		}

		// Cannot buy own product
		if product.SellerID == userID {
			return models.ErrCannotBuyOwnProduct
		}

		// Check stock
		if product.Stock < input.Quantity {
			return models.ErrInsufficientStock
		}

		// Get or create cart
		cart, err = s.cartRepo.FindOrCreate(ctx, tenantID, userID)
		if err != nil {
			return fmt.Errorf("failed to get cart: %w", err)
		}

		// Check if item already in cart
		existingItem, err := s.cartRepo.FindItem(ctx, tenantID, cart.ID, input.ProductID)
		if err == nil {
			// Update quantity
			newQty := existingItem.Quantity + input.Quantity
			if product.Stock < newQty {
				return models.ErrInsufficientStock
			}
			if err := s.cartRepo.UpdateItemQuantity(ctx, tenantID, cart.ID, input.ProductID, newQty); err != nil {
				return fmt.Errorf("failed to update quantity: %w", err)
			}
		} else {
			// Add new item
			item := &models.CartItem{
				TenantID:  tenantID,
				CartID:    cart.ID,
				ProductID: input.ProductID,
				Quantity:  input.Quantity,
			}
			if err := s.cartRepo.AddItem(ctx, item); err != nil {
				return fmt.Errorf("failed to add item: %w", err)
			}
		}

		// Reload cart
		cart, _ = s.cartRepo.GetWithItems(ctx, tenantID, userID)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(cart), nil
}

// UpdateItemQuantity updates item quantity
func (s *CartService) UpdateItemQuantity(ctx context.Context, tenantID, userID, productID uuid.UUID, input *UpdateCartItemInput) (*CartResponse, error) {
	var cart *models.Cart

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		var err error
		cart, err = s.cartRepo.GetWithItems(ctx, tenantID, userID)
		if err != nil {
			return models.ErrCartNotFound
		}

		// Verify product stock
		product, err := s.productRepo.FindByID(ctx, tenantID, productID)
		if err != nil {
			return models.ErrProductNotFound
		}

		if product.Stock < input.Quantity {
			return models.ErrInsufficientStock
		}

		if err := s.cartRepo.UpdateItemQuantity(ctx, tenantID, cart.ID, productID, input.Quantity); err != nil {
			return fmt.Errorf("failed to update quantity: %w", err)
		}

		cart, _ = s.cartRepo.GetWithItems(ctx, tenantID, userID)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(cart), nil
}

// RemoveItem removes item from cart
func (s *CartService) RemoveItem(ctx context.Context, tenantID, userID, productID uuid.UUID) (*CartResponse, error) {
	var cart *models.Cart

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		var err error
		cart, err = s.cartRepo.GetWithItems(ctx, tenantID, userID)
		if err != nil {
			return models.ErrCartNotFound
		}

		if err := s.cartRepo.RemoveItem(ctx, tenantID, cart.ID, productID); err != nil {
			return fmt.Errorf("failed to remove item: %w", err)
		}

		cart, _ = s.cartRepo.GetWithItems(ctx, tenantID, userID)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(cart), nil
}

// ClearCart clears the cart
func (s *CartService) ClearCart(ctx context.Context, tenantID, userID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		cart, err := s.cartRepo.GetWithItems(ctx, tenantID, userID)
		if err != nil {
			return models.ErrCartNotFound
		}

		return s.cartRepo.ClearCart(ctx, tenantID, cart.ID)
	})
}

func (s *CartService) toResponse(cart *models.Cart) *CartResponse {
	items := make([]CartItemResponse, len(cart.Items))
	totalItems := 0
	totalPrice := 0

	for i, item := range cart.Items {
		var image string
		if item.Product != nil {
			var images []string
			json.Unmarshal([]byte(item.Product.Images), &images)
			if len(images) > 0 {
				image = images[0]
			}
		}

		unitPrice := 0
		productName := ""
		if item.Product != nil {
			unitPrice = item.Product.Price
			productName = item.Product.Title
		}

		subtotal := unitPrice * item.Quantity
		totalItems += item.Quantity
		totalPrice += subtotal

		items[i] = CartItemResponse{
			ProductID:   item.ProductID,
			ProductName: productName,
			UnitPrice:   unitPrice,
			Quantity:    item.Quantity,
			Subtotal:    subtotal,
			Image:       image,
		}
	}

	return &CartResponse{
		ID:         cart.ID,
		Items:      items,
		TotalItems: totalItems,
		TotalPrice: totalPrice,
	}
}

// OrderService handles order business logic
type OrderService struct {
	orderRepo   OrderRepository
	cartRepo    CartRepository
	productRepo ProductRepository
	eventBus    *events.EventBus
	tm          database.TransactionManager
}

// NewOrderService creates a new order service
func NewOrderService(
	orderRepo OrderRepository,
	cartRepo CartRepository,
	productRepo ProductRepository,
	eventBus *events.EventBus,
	tm database.TransactionManager,
) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		cartRepo:    cartRepo,
		productRepo: productRepo,
		eventBus:    eventBus,
		tm:          tm,
	}
}

// CreateFromCart creates order from cart
func (s *OrderService) CreateFromCart(ctx context.Context, tenantID, buyerID uuid.UUID, input *CreateOrderInput) (*OrderResponse, error) {
	var order *models.Order

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		cart, err := s.cartRepo.GetWithItems(ctx, tenantID, buyerID)
		if err != nil || len(cart.Items) == 0 {
			return fmt.Errorf("cart is empty")
		}

		// Calculate total and create order items
		var totalAmount int
		orderItems := make([]models.OrderItem, len(cart.Items))

		for i, item := range cart.Items {
			product, err := s.productRepo.FindByID(ctx, tenantID, item.ProductID)
			if err != nil {
				return models.ErrProductNotFound
			}

			// Check stock
			if product.Stock < item.Quantity {
				return models.ErrInsufficientStock
			}

			// Decrement stock
			if err := s.productRepo.DecrementStock(ctx, tenantID, product.ID, item.Quantity); err != nil {
				return fmt.Errorf("failed to update stock: %w", err)
			}

			subtotal := product.Price * item.Quantity
			totalAmount += subtotal

			orderItems[i] = models.OrderItem{
				TenantID:  tenantID,
				ProductID: product.ID,
				SellerID:  product.SellerID,
				Quantity:  item.Quantity,
				UnitPrice: product.Price,
			}
		}

		addressJSON, _ := json.Marshal(input.Address)

		order = &models.Order{
			TenantID:    tenantID,
			BuyerID:     buyerID,
			TotalAmount: totalAmount,
			Status:      models.OrderStatusPending,
			Address:     string(addressJSON),
			Items:       orderItems,
		}

		if err := s.orderRepo.Create(ctx, order); err != nil {
			return fmt.Errorf("failed to create order: %w", err)
		}

		// Clear cart
		s.cartRepo.ClearCart(ctx, tenantID, cart.ID)

		// Publish event for XP
		if s.eventBus != nil {
			s.eventBus.Publish(ctx, events.EventOrderPlaced, tenantID, map[string]interface{}{
				"user_id":  buyerID.String(),
				"order_id": order.ID.String(),
				"amount":   totalAmount,
			})
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(order), nil
}

// GetByID returns order by ID
func (s *OrderService) GetByID(ctx context.Context, tenantID, orderID, userID uuid.UUID) (*OrderResponse, error) {
	order, err := s.orderRepo.FindByID(ctx, tenantID, orderID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrOrderNotFound
		}
		return nil, err
	}

	// Verify access
	if order.BuyerID != userID {
		// Check if user is a seller in this order
		isSeller := false
		for _, item := range order.Items {
			if item.SellerID == userID {
				isSeller = true
				break
			}
		}
		if !isSeller {
			return nil, fmt.Errorf("unauthorized")
		}
	}

	return s.toResponse(order), nil
}

// ListBuyerOrders returns orders for a buyer
func (s *OrderService) ListBuyerOrders(ctx context.Context, tenantID, buyerID uuid.UUID, page, pageSize int) ([]OrderResponse, int64, error) {
	orders, total, err := s.orderRepo.ListByBuyer(ctx, tenantID, buyerID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]OrderResponse, len(orders))
	for i, o := range orders {
		responses[i] = *s.toResponse(&o)
	}

	return responses, total, nil
}

// ListSellerOrders returns orders for a seller
func (s *OrderService) ListSellerOrders(ctx context.Context, tenantID, sellerID uuid.UUID, page, pageSize int) ([]OrderResponse, int64, error) {
	orders, total, err := s.orderRepo.ListBySeller(ctx, tenantID, sellerID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]OrderResponse, len(orders))
	for i, o := range orders {
		responses[i] = *s.toResponse(&o)
	}

	return responses, total, nil
}

// UpdateStatus updates order status
func (s *OrderService) UpdateStatus(ctx context.Context, tenantID, orderID uuid.UUID, status models.OrderStatus) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.orderRepo.UpdateStatus(ctx, tenantID, orderID, status); err != nil {
			return fmt.Errorf("failed to update status: %w", err)
		}

		// If completed, publish event for XP
		if status == models.OrderStatusDelivered && s.eventBus != nil {
			order, _ := s.orderRepo.FindByID(ctx, tenantID, orderID)
			if order != nil {
				s.eventBus.Publish(ctx, events.EventOrderCompleted, tenantID, map[string]interface{}{
					"user_id":  order.BuyerID.String(),
					"order_id": order.ID.String(),
				})
			}
		}
		return nil
	})
}

func (s *OrderService) toResponse(order *models.Order) *OrderResponse {
	var address Address
	json.Unmarshal([]byte(order.Address), &address)

	items := make([]OrderItemResponse, len(order.Items))
	for i, item := range order.Items {
		items[i] = OrderItemResponse{
			ProductID: item.ProductID,
			SellerID:  item.SellerID,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
		}
	}

	return &OrderResponse{
		ID:          order.ID,
		BuyerID:     order.BuyerID,
		TotalAmount: order.TotalAmount,
		Status:      string(order.Status),
		PaymentID:   order.PaymentID,
		Address:     address,
		Items:       items,
		CreatedAt:   order.CreatedAt,
	}
}
