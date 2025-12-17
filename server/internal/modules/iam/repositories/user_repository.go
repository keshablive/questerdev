package repositories

import (
	"context"

	"quester/internal/modules/iam/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserRepository handles user data access
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create creates a new user
// CRITICAL: Always include TenantID in all operations
func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(user).Error
}

// FindByID finds a user by ID within a tenant
// CRITICAL: Always filter by TenantID
func (r *UserRepository) FindByID(ctx context.Context, tenantID, userID uuid.UUID) (*models.User, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var user models.User
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, userID).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmail finds a user by email within a tenant
// CRITICAL: Always filter by TenantID
func (r *UserRepository) FindByEmail(ctx context.Context, tenantID uuid.UUID, email string) (*models.User, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var user models.User
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND email = ?", tenantID, email).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Update updates a user
// CRITICAL: Always filter by TenantID
func (r *UserRepository) Update(ctx context.Context, tenantID uuid.UUID, user *models.User) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, user.ID).
		Updates(user).Error
}

// Delete soft deletes a user
// CRITICAL: Always filter by TenantID
func (r *UserRepository) Delete(ctx context.Context, tenantID, userID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, userID).
		Delete(&models.User{}).Error
}

// List lists users with pagination
// CRITICAL: Always filter by TenantID
func (r *UserRepository) List(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.User, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var users []models.User
	var total int64

	offset := (page - 1) * pageSize

	// Count total
	if err := db.WithContext(ctx).
		Model(&models.User{}).
		Where("tenant_id = ?", tenantID).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	if err := db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Offset(offset).
		Limit(pageSize).
		Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}
