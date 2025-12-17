package services

import (
	"context"

	"quester/internal/modules/iam/models"

	"github.com/google/uuid"
)

// UserRepository defines the interface for user data access
type UserRepository interface {
	FindByID(ctx context.Context, tenantID, userID uuid.UUID) (*models.User, error)
	FindByEmail(ctx context.Context, tenantID uuid.UUID, email string) (*models.User, error)
	Create(ctx context.Context, user *models.User) error
	Update(ctx context.Context, tenantID uuid.UUID, user *models.User) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
	List(ctx context.Context, tenantID uuid.UUID, page, pageSize int) ([]models.User, int64, error)
}

// RoleRepository defines the interface for role data access
type RoleRepository interface {
	Create(ctx context.Context, role *models.Role) error
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Role, error)
	GetByName(ctx context.Context, tenantID uuid.UUID, name string) (*models.Role, error)
	List(ctx context.Context, tenantID uuid.UUID) ([]models.Role, error)
	Update(ctx context.Context, role *models.Role) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
	GetByUserID(ctx context.Context, tenantID, userID uuid.UUID) ([]models.Role, error)
	AssignToUser(ctx context.Context, tenantID, userID, roleID uuid.UUID) error
	RemoveFromUser(ctx context.Context, tenantID, userID, roleID uuid.UUID) error
	AssignPermission(ctx context.Context, roleID, permissionID uuid.UUID) error
	RemovePermission(ctx context.Context, roleID, permissionID uuid.UUID) error
}

// SessionRepository defines the interface for session data access
type SessionRepository interface {
	Create(ctx context.Context, session *models.Session) error
	FindByRefreshToken(ctx context.Context, tenantID uuid.UUID, refreshToken string) (*models.Session, error)
	FindByUserID(ctx context.Context, tenantID, userID uuid.UUID) ([]models.Session, error)
	DeleteByUserID(ctx context.Context, tenantID, userID uuid.UUID) error
	Delete(ctx context.Context, tenantID, sessionID uuid.UUID) error
	DeleteExpired(ctx context.Context) (int64, error)
}

// PermissionRepository defines the interface for permission data access
type PermissionRepository interface {
	Create(ctx context.Context, permission *models.Permission) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Permission, error)
	GetByResourceAction(ctx context.Context, resource, action string) (*models.Permission, error)
	List(ctx context.Context) ([]models.Permission, error)
	GetByRoleID(ctx context.Context, roleID uuid.UUID) ([]models.Permission, error)
	GetByUserID(ctx context.Context, tenantID, userID uuid.UUID) ([]models.Permission, error)
	HasPermission(ctx context.Context, tenantID, userID uuid.UUID, resource, action string) (bool, error)
}

// PasswordResetRepository defines the interface for password reset token data access
type PasswordResetRepository interface {
	Create(ctx context.Context, reset *models.PasswordReset) error
	FindByToken(ctx context.Context, tenantID uuid.UUID, token string) (*models.PasswordReset, error)
	MarkUsed(ctx context.Context, tenantID, id uuid.UUID) error
	DeleteByUserID(ctx context.Context, tenantID, userID uuid.UUID) error
	DeleteExpired(ctx context.Context) (int64, error)
	// Note: GenerateToken is a utility function, not part of the repository data access interface
}
