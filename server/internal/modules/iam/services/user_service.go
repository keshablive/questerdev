package services

import (
	"context"
	"errors"
	"fmt"

	"quester/internal/modules/iam/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// UserService handles user business logic
type UserService struct {
	userRepo UserRepository
	tm       database.TransactionManager
}

// NewUserService creates a new user service
func NewUserService(userRepo UserRepository, tm database.TransactionManager) *UserService {
	return &UserService{
		userRepo: userRepo,
		tm:       tm,
	}
}

// CreateUserInput represents input for creating a user
type CreateUserInput struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// Create creates a new user
func (s *UserService) Create(ctx context.Context, tenantID uuid.UUID, input CreateUserInput) (*models.User, error) {
	var user *models.User

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		// Check if user already exists
		existing, _ := s.userRepo.FindByEmail(ctx, tenantID, input.Email)
		if existing != nil {
			return errors.New("user with this email already exists")
		}

		// Hash password (bcrypt cost 12+)
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
		if err != nil {
			return fmt.Errorf("failed to hash password: %w", err)
		}

		user = &models.User{
			TenantID:  tenantID,
			Email:     input.Email,
			Password:  string(hashedPassword),
			FirstName: input.FirstName,
			LastName:  input.LastName,
			IsActive:  true,
		}

		if err := s.userRepo.Create(ctx, user); err != nil {
			return fmt.Errorf("failed to create user: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetByID gets a user by ID
func (s *UserService) GetByID(ctx context.Context, tenantID, userID uuid.UUID) (*models.User, error) {
	user, err := s.userRepo.FindByID(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}
	return user, nil
}

// List lists users with pagination
func (s *UserService) List(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}

	users, total, err := s.userRepo.List(ctx, tenantID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}

	return users, total, nil
}

// VerifyPassword verifies a user's password
func (s *UserService) VerifyPassword(ctx context.Context, tenantID uuid.UUID, email, password string) (*models.User, error) {
	user, err := s.userRepo.FindByEmail(ctx, tenantID, email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	if !user.IsActive {
		return nil, errors.New("user account is inactive")
	}

	return user, nil
}
