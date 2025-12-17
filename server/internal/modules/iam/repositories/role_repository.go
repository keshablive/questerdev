package repositories

import (
	"context"

	"quester/internal/modules/iam/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RoleRepository handles role database operations
type RoleRepository struct {
	db *gorm.DB
}

// NewRoleRepository creates a new role repository
func NewRoleRepository(db *gorm.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

// Create creates a new role
func (r *RoleRepository) Create(ctx context.Context, role *models.Role) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(role).Error
}

// GetByID retrieves a role by ID with TenantID filter
func (r *RoleRepository) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Role, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var role models.Role
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Preload("Permissions").
		First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// GetByName retrieves a role by name with TenantID filter
func (r *RoleRepository) GetByName(ctx context.Context, tenantID uuid.UUID, name string) (*models.Role, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var role models.Role
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND name = ?", tenantID, name).
		Preload("Permissions").
		First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// List retrieves all roles for a tenant
func (r *RoleRepository) List(ctx context.Context, tenantID uuid.UUID) ([]models.Role, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var roles []models.Role
	err := db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Preload("Permissions").
		Find(&roles).Error
	return roles, err
}

// Update updates a role
func (r *RoleRepository) Update(ctx context.Context, role *models.Role) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", role.TenantID, role.ID).
		Updates(role).Error
}

// Delete deletes a role
func (r *RoleRepository) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Delete(&models.Role{}).Error
}

// GetByUserID retrieves all roles for a user
func (r *RoleRepository) GetByUserID(ctx context.Context, tenantID, userID uuid.UUID) ([]models.Role, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var user models.User
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, userID).
		Preload("Roles.Permissions").
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return user.Roles, nil
}

// AssignToUser assigns a role to a user
func (r *RoleRepository) AssignToUser(ctx context.Context, tenantID, userID, roleID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Exec(
		"INSERT INTO user_roles (user_id, role_id) VALUES (?, ?) ON CONFLICT DO NOTHING",
		userID, roleID,
	).Error
}

// RemoveFromUser removes a role from a user
func (r *RoleRepository) RemoveFromUser(ctx context.Context, tenantID, userID, roleID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Exec(
		"DELETE FROM user_roles WHERE user_id = ? AND role_id = ?",
		userID, roleID,
	).Error
}

// AssignPermission assigns a permission to a role
func (r *RoleRepository) AssignPermission(ctx context.Context, roleID, permissionID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Exec(
		"INSERT INTO role_permissions (role_id, permission_id) VALUES (?, ?) ON CONFLICT DO NOTHING",
		roleID, permissionID,
	).Error
}

// RemovePermission removes a permission from a role
func (r *RoleRepository) RemovePermission(ctx context.Context, roleID, permissionID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Exec(
		"DELETE FROM role_permissions WHERE role_id = ? AND permission_id = ?",
		roleID, permissionID,
	).Error
}
