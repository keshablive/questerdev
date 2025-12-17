package repositories

import (
	"context"

	"quester/internal/modules/iam/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PermissionRepository handles permission database operations
type PermissionRepository struct {
	db *gorm.DB
}

// NewPermissionRepository creates a new permission repository
func NewPermissionRepository(db *gorm.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

// Create creates a new permission
func (r *PermissionRepository) Create(ctx context.Context, permission *models.Permission) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(permission).Error
}

// GetByID retrieves a permission by ID
func (r *PermissionRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Permission, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var permission models.Permission
	err := db.WithContext(ctx).
		Where("id = ?", id).
		First(&permission).Error
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

// GetByResourceAction retrieves a permission by resource and action
func (r *PermissionRepository) GetByResourceAction(ctx context.Context, resource, action string) (*models.Permission, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var permission models.Permission
	err := db.WithContext(ctx).
		Where("resource = ? AND action = ?", resource, action).
		First(&permission).Error
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

// List retrieves all permissions
func (r *PermissionRepository) List(ctx context.Context) ([]models.Permission, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var permissions []models.Permission
	err := db.WithContext(ctx).Find(&permissions).Error
	return permissions, err
}

// GetByRoleID retrieves all permissions for a role
func (r *PermissionRepository) GetByRoleID(ctx context.Context, roleID uuid.UUID) ([]models.Permission, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var role models.Role
	err := db.WithContext(ctx).
		Preload("Permissions").
		First(&role, roleID).Error
	if err != nil {
		return nil, err
	}
	return role.Permissions, nil
}

// GetByUserID retrieves all permissions for a user (via roles)
func (r *PermissionRepository) GetByUserID(ctx context.Context, tenantID, userID uuid.UUID) ([]models.Permission, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var permissions []models.Permission
	err := db.WithContext(ctx).
		Raw(`
			SELECT DISTINCT p.*
			FROM permissions p
			JOIN role_permissions rp ON p.id = rp.permission_id
			JOIN user_roles ur ON rp.role_id = ur.role_id
			JOIN users u ON ur.user_id = u.id
			WHERE u.id = ? AND u.tenant_id = ?
		`, userID, tenantID).
		Scan(&permissions).Error
	return permissions, err
}

// HasPermission checks if a user has a specific permission
func (r *PermissionRepository) HasPermission(ctx context.Context, tenantID, userID uuid.UUID, resource, action string) (bool, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var count int64
	err := db.WithContext(ctx).
		Raw(`
			SELECT COUNT(*)
			FROM permissions p
			JOIN role_permissions rp ON p.id = rp.permission_id
			JOIN user_roles ur ON rp.role_id = ur.role_id
			JOIN users u ON ur.user_id = u.id
			WHERE u.id = ? AND u.tenant_id = ? AND p.resource = ? AND p.action = ?
		`, userID, tenantID, resource, action).
		Scan(&count).Error
	return count > 0, err
}
