package services_test

import (
	"context"
	"testing"
	"time"

	"quester/internal/modules/iam/models"
	"quester/internal/modules/iam/services"
	"quester/internal/shared/jwt"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mocks ---

type MockTransactionManager struct {
	mock.Mock
}

func (m *MockTransactionManager) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	// Execute the function directly for testing
	return fn(ctx)
}

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) FindByID(ctx context.Context, tenantID, userID uuid.UUID) (*models.User, error) {
	args := m.Called(ctx, tenantID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, tenantID uuid.UUID, email string) (*models.User, error) {
	args := m.Called(ctx, tenantID, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) Create(ctx context.Context, user *models.User) error {
	args := m.Called(ctx, user)
	// IMPORTANT: Update the user ID if the mock logic expects it, or just return nil
	// For testing "Register_Success", the service expects user ID to be set (which it is by service logic or model default)
	// But `services.Register` generates the ID via &models.User struct literal?
	// Actually GORM does it via `default:gen_random_uuid()`.
	// In unit test, we must manually set the ID because DB is mocked.
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	return args.Error(0)
}

func (m *MockUserRepository) Update(ctx context.Context, tenantID uuid.UUID, user *models.User) error {
	args := m.Called(ctx, tenantID, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	args := m.Called(ctx, tenantID, id)
	return args.Error(0)
}

func (m *MockUserRepository) List(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.User, int64, error) {
	args := m.Called(ctx, tenantID, page, pageSize)
	return args.Get(0).([]models.User), args.Get(1).(int64), args.Error(2)
}

type MockSessionRepository struct {
	mock.Mock
}

func (m *MockSessionRepository) Create(ctx context.Context, session *models.Session) error {
	args := m.Called(ctx, session)
	return args.Error(0)
}

func (m *MockSessionRepository) FindByRefreshToken(ctx context.Context, tenantID uuid.UUID, refreshToken string) (*models.Session, error) {
	args := m.Called(ctx, tenantID, refreshToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Session), args.Error(1)
}

func (m *MockSessionRepository) FindByUserID(ctx context.Context, tenantID, userID uuid.UUID) ([]models.Session, error) {
	args := m.Called(ctx, tenantID, userID)
	return args.Get(0).([]models.Session), args.Error(1)
}

func (m *MockSessionRepository) DeleteByUserID(ctx context.Context, tenantID, userID uuid.UUID) error {
	args := m.Called(ctx, tenantID, userID)
	return args.Error(0)
}

func (m *MockSessionRepository) Delete(ctx context.Context, tenantID, sessionID uuid.UUID) error {
	args := m.Called(ctx, tenantID, sessionID)
	return args.Error(0)
}

func (m *MockSessionRepository) DeleteExpired(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

type MockPasswordResetRepository struct {
	mock.Mock
}

func (m *MockPasswordResetRepository) Create(ctx context.Context, reset *models.PasswordReset) error {
	args := m.Called(ctx, reset)
	return args.Error(0)
}

func (m *MockPasswordResetRepository) FindByToken(ctx context.Context, tenantID uuid.UUID, token string) (*models.PasswordReset, error) {
	args := m.Called(ctx, tenantID, token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.PasswordReset), args.Error(1)
}

func (m *MockPasswordResetRepository) MarkUsed(ctx context.Context, tenantID, id uuid.UUID) error {
	args := m.Called(ctx, tenantID, id)
	return args.Error(0)
}

func (m *MockPasswordResetRepository) DeleteByUserID(ctx context.Context, tenantID, userID uuid.UUID) error {
	args := m.Called(ctx, tenantID, userID)
	return args.Error(0)
}

func (m *MockPasswordResetRepository) DeleteExpired(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

type MockEmailService struct {
	mock.Mock
}

func (m *MockEmailService) SendPasswordReset(ctx context.Context, to, name, link string) error {
	args := m.Called(ctx, to, name, link)
	return args.Error(0)
}

func (m *MockEmailService) SendWelcome(ctx context.Context, to, name string) error {
	args := m.Called(ctx, to, name)
	return args.Error(0)
}

// --- Tests ---

func TestAuthService_Register_Success(t *testing.T) {
	// Setup
	jwt.Init(&jwt.Config{
		Secret:        "test-secret",
		Expiry:        time.Hour,
		RefreshExpiry: time.Hour * 24,
		Issuer:        "test-issuer",
	})

	mockUserRepo := new(MockUserRepository)
	mockSessionRepo := new(MockSessionRepository)
	mockResetRepo := new(MockPasswordResetRepository)
	mockEmailService := new(MockEmailService)
	mockTM := new(MockTransactionManager)

	service := services.NewAuthService(
		mockUserRepo,
		mockSessionRepo,
		mockResetRepo,
		mockEmailService,
		"http://localhost:3000",
		nil, nil, // OAuth clients
		mockTM,
	)

	ctx := context.Background()
	tenantID := uuid.New()
	input := services.RegisterInput{
		Email:     "newuser@example.com",
		Password:  "SecurePassword123!",
		FirstName: "John",
		LastName:  "Doe",
	}

	// Expectations
	mockUserRepo.On("FindByEmail", ctx, tenantID, input.Email).Return((*models.User)(nil), nil)
	mockUserRepo.On("Create", ctx, mock.AnythingOfType("*models.User")).Return(nil)
	mockSessionRepo.On("Create", ctx, mock.AnythingOfType("*models.Session")).Return(nil)

	// Execute
	resp, err := service.Register(ctx, tenantID, input)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, input.Email, resp.User.Email)
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)

	mockUserRepo.AssertExpectations(t)
	mockSessionRepo.AssertExpectations(t)
}

func TestAuthService_Register_DuplicateEmail(t *testing.T) {
	// Setup
	mockUserRepo := new(MockUserRepository)
	mockTM := new(MockTransactionManager)

	service := services.NewAuthService(
		mockUserRepo, nil, nil, nil, "", nil, nil, mockTM,
	)

	ctx := context.Background()
	tenantID := uuid.New()
	input := services.RegisterInput{
		Email:     "existing@example.com",
		Password:  "SecurePassword123!",
		FirstName: "John",
		LastName:  "Doe",
	}

	// Expectations
	existingUser := &models.User{ID: uuid.New(), Email: input.Email}
	mockUserRepo.On("FindByEmail", ctx, tenantID, input.Email).Return(existingUser, nil)

	// Execute
	resp, err := service.Register(ctx, tenantID, input)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "already exists") // Check for conflict message

	mockUserRepo.AssertExpectations(t)
}
