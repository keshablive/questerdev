package services_test

import (
	"context"
	"testing"

	"quester/internal/modules/marketplace/models"
	"quester/internal/modules/marketplace/services"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mocks ---

type MockTransactionManager struct {
	mock.Mock
}

func (m *MockTransactionManager) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

type MockCartRepository struct {
	mock.Mock
}

func (m *MockCartRepository) FindOrCreate(ctx context.Context, tenantID, userID uuid.UUID) (*models.Cart, error) {
	args := m.Called(ctx, tenantID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Cart), args.Error(1)
}

func (m *MockCartRepository) GetWithItems(ctx context.Context, tenantID, userID uuid.UUID) (*models.Cart, error) {
	args := m.Called(ctx, tenantID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Cart), args.Error(1)
}

func (m *MockCartRepository) AddItem(ctx context.Context, item *models.CartItem) error {
	return nil
}
func (m *MockCartRepository) UpdateItemQuantity(ctx context.Context, tenantID, cartID, productID uuid.UUID, quantity int) error {
	return nil
}
func (m *MockCartRepository) RemoveItem(ctx context.Context, tenantID, cartID, productID uuid.UUID) error {
	return nil
}
func (m *MockCartRepository) ClearCart(ctx context.Context, tenantID, cartID uuid.UUID) error {
	args := m.Called(ctx, tenantID, cartID)
	return args.Error(0)
}
func (m *MockCartRepository) FindItem(ctx context.Context, tenantID, cartID, productID uuid.UUID) (*models.CartItem, error) {
	return nil, nil
}

type MockProductRepository struct {
	mock.Mock
}

func (m *MockProductRepository) FindByID(ctx context.Context, tenantID, productID uuid.UUID) (*models.Product, error) {
	args := m.Called(ctx, tenantID, productID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Product), args.Error(1)
}

func (m *MockProductRepository) DecrementStock(ctx context.Context, tenantID, productID uuid.UUID, quantity int) error {
	args := m.Called(ctx, tenantID, productID, quantity)
	return args.Error(0)
}

func (m *MockProductRepository) Create(ctx context.Context, product *models.Product) error {
	return nil
}
func (m *MockProductRepository) Update(ctx context.Context, tenantID uuid.UUID, product *models.Product) error {
	return nil
}
func (m *MockProductRepository) Delete(ctx context.Context, tenantID, productID uuid.UUID) error {
	return nil
}
func (m *MockProductRepository) List(ctx context.Context, tenantID uuid.UUID, category string, page, pageSize int) ([]models.Product, int64, error) {
	return nil, 0, nil
}
func (m *MockProductRepository) ListBySeller(ctx context.Context, tenantID, sellerID uuid.UUID, page, pageSize int) ([]models.Product, int64, error) {
	return nil, 0, nil
}
func (m *MockProductRepository) Search(ctx context.Context, tenantID uuid.UUID, query string, page, pageSize int) ([]models.Product, int64, error) {
	return nil, 0, nil
}

type MockOrderRepository struct {
	mock.Mock
}

func (m *MockOrderRepository) Create(ctx context.Context, order *models.Order) error {
	args := m.Called(ctx, order)
	if order.ID == uuid.Nil {
		order.ID = uuid.New()
	}
	return args.Error(0)
}

func (m *MockOrderRepository) FindByID(ctx context.Context, tenantID, orderID uuid.UUID) (*models.Order, error) {
	return nil, nil
}
func (m *MockOrderRepository) Update(ctx context.Context, tenantID uuid.UUID, order *models.Order) error {
	return nil
}
func (m *MockOrderRepository) ListByBuyer(ctx context.Context, tenantID, buyerID uuid.UUID, page, pageSize int) ([]models.Order, int64, error) {
	return nil, 0, nil
}
func (m *MockOrderRepository) ListBySeller(ctx context.Context, tenantID, sellerID uuid.UUID, page, pageSize int) ([]models.Order, int64, error) {
	return nil, 0, nil
}
func (m *MockOrderRepository) UpdateStatus(ctx context.Context, tenantID, orderID uuid.UUID, status models.OrderStatus) error {
	return nil
}
func (m *MockOrderRepository) UpdatePaymentID(ctx context.Context, tenantID, orderID uuid.UUID, paymentID string) error {
	return nil
}

// --- Tests ---

func TestOrderService_CreateFromCart_Success(t *testing.T) {
	// Setup
	mockCartRepo := new(MockCartRepository)
	mockProductRepo := new(MockProductRepository)
	mockOrderRepo := new(MockOrderRepository)
	mockTM := new(MockTransactionManager)

	service := services.NewOrderService(
		mockOrderRepo,
		mockCartRepo,
		mockProductRepo,
		nil, // EventBus
		mockTM,
	)

	ctx := context.Background()
	tenantID := uuid.New()
	buyerID := uuid.New()
	productID := uuid.New()
	cartID := uuid.New()

	product := &models.Product{
		ID:       productID,
		TenantID: tenantID,
		SellerID: uuid.New(),
		Title:    "Test Product",
		Price:    100,
		Stock:    10,
	}

	cartItem := models.CartItem{
		ProductID: productID,
		Quantity:  2,
		Product:   product,
	}

	cart := &models.Cart{
		ID:       cartID,
		TenantID: tenantID,
		UserID:   buyerID,
		Items:    []models.CartItem{cartItem},
	}

	input := &services.CreateOrderInput{
		Address: services.Address{
			Line1: "123 Test St",
			City:  "Test City",
		},
	}

	// Expectations
	mockCartRepo.On("GetWithItems", ctx, tenantID, buyerID).Return(cart, nil)
	mockProductRepo.On("FindByID", ctx, tenantID, productID).Return(product, nil)
	mockProductRepo.On("DecrementStock", ctx, tenantID, productID, 2).Return(nil)
	mockOrderRepo.On("Create", ctx, mock.AnythingOfType("*models.Order")).Return(nil)
	mockCartRepo.On("ClearCart", ctx, tenantID, cartID).Return(nil)

	// Execute
	resp, err := service.CreateFromCart(ctx, tenantID, buyerID, input)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, 200, resp.TotalAmount)
	assert.Equal(t, string(models.OrderStatusPending), resp.Status)

	mockCartRepo.AssertExpectations(t)
	mockProductRepo.AssertExpectations(t)
	mockOrderRepo.AssertExpectations(t)
}

func TestOrderService_CreateFromCart_InsufficientStock(t *testing.T) {
	// Setup
	mockCartRepo := new(MockCartRepository)
	mockProductRepo := new(MockProductRepository)
	mockOrderRepo := new(MockOrderRepository)
	mockTM := new(MockTransactionManager)

	service := services.NewOrderService(
		mockOrderRepo,
		mockCartRepo,
		mockProductRepo,
		nil,
		mockTM,
	)

	ctx := context.Background()
	tenantID := uuid.New()
	buyerID := uuid.New()
	productID := uuid.New()

	product := &models.Product{
		ID:    productID,
		Price: 100,
		Stock: 1, // Only 1 in stock
	}

	cartItem := models.CartItem{
		ProductID: productID,
		Quantity:  2, // Want 2
	}

	cart := &models.Cart{
		Items: []models.CartItem{cartItem},
	}

	input := &services.CreateOrderInput{}

	// Expectations
	mockCartRepo.On("GetWithItems", ctx, tenantID, buyerID).Return(cart, nil)
	mockProductRepo.On("FindByID", ctx, tenantID, productID).Return(product, nil)
	// DecrementStock should NOT be called
	// Order Create should NOT be called

	// Execute
	resp, err := service.CreateFromCart(ctx, tenantID, buyerID, input)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Equal(t, models.ErrInsufficientStock, err)

	mockProductRepo.AssertExpectations(t)
}
