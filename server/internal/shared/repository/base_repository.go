package repository

import (
	"context"
	"fmt"

	"quester/internal/shared/errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ListOptions represents pagination and filtering options
type ListOptions struct {
	Page     int
	PageSize int
	OrderBy  string
	Order    string // "asc" or "desc"
}

// DefaultListOptions returns default list options
func DefaultListOptions() ListOptions {
	return ListOptions{
		Page:     1,
		PageSize: 20,
		OrderBy:  "created_at",
		Order:    "desc",
	}
}

// Normalize validates and normalizes list options
func (o *ListOptions) Normalize() {
	if o.Page < 1 {
		o.Page = 1
	}
	if o.PageSize < 1 {
		o.PageSize = 20
	}
	if o.PageSize > 100 {
		o.PageSize = 100
	}
	if o.OrderBy == "" {
		o.OrderBy = "created_at"
	}
	if o.Order != "asc" && o.Order != "desc" {
		o.Order = "desc"
	}
}

// Offset returns the offset for pagination
func (o *ListOptions) Offset() int {
	return (o.Page - 1) * o.PageSize
}

// BaseRepository provides common CRUD operations
// CRITICAL: All operations MUST include TenantID filtering
type BaseRepository[T any] struct {
	db *gorm.DB
}

// NewBaseRepository creates a new base repository
func NewBaseRepository[T any](db *gorm.DB) *BaseRepository[T] {
	return &BaseRepository[T]{db: db}
}

// Create creates a new entity
func (r *BaseRepository[T]) Create(ctx context.Context, entity *T) error {
	if err := r.db.WithContext(ctx).Create(entity).Error; err != nil {
		return fmt.Errorf("failed to create: %w", err)
	}
	return nil
}

// FindByID finds an entity by ID within a tenant
// CRITICAL: Always filter by TenantID
func (r *BaseRepository[T]) FindByID(ctx context.Context, tenantID, id uuid.UUID) (*T, error) {
	var entity T
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&entity).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find: %w", err)
	}
	return &entity, nil
}

// Update updates an entity
// CRITICAL: Always filter by TenantID
func (r *BaseRepository[T]) Update(ctx context.Context, tenantID uuid.UUID, entity *T) error {
	result := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Save(entity)

	if result.Error != nil {
		return fmt.Errorf("failed to update: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.ErrNotFound
	}
	return nil
}

// Delete soft deletes an entity
// CRITICAL: Always filter by TenantID
func (r *BaseRepository[T]) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	var entity T
	result := r.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Delete(&entity)

	if result.Error != nil {
		return fmt.Errorf("failed to delete: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.ErrNotFound
	}
	return nil
}

// List lists entities with pagination
// CRITICAL: Always filter by TenantID
func (r *BaseRepository[T]) List(ctx context.Context, tenantID uuid.UUID, opts ListOptions) ([]T, int64, error) {
	opts.Normalize()

	var entities []T
	var total int64

	// Count total
	if err := r.db.WithContext(ctx).
		Model(new(T)).
		Where("tenant_id = ?", tenantID).
		Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count: %w", err)
	}

	// Get paginated results
	orderClause := fmt.Sprintf("%s %s", opts.OrderBy, opts.Order)
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order(orderClause).
		Offset(opts.Offset()).
		Limit(opts.PageSize).
		Find(&entities).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list: %w", err)
	}

	return entities, total, nil
}

// Exists checks if an entity exists
// CRITICAL: Always filter by TenantID
func (r *BaseRepository[T]) Exists(ctx context.Context, tenantID, id uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(new(T)).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Count(&count).Error

	if err != nil {
		return false, fmt.Errorf("failed to check existence: %w", err)
	}
	return count > 0, nil
}

// DB returns the underlying database connection for custom queries
func (r *BaseRepository[T]) DB() *gorm.DB {
	return r.db
}
