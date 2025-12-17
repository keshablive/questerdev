package services

import (
	"context"
	"fmt"

	"quester/internal/modules/iam/models"
	"quester/internal/shared/database"
	"quester/internal/shared/validation"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RoleService handles role business logic
type RoleService struct {
	roleRepo       RoleRepository
	permissionRepo PermissionRepository
	tm             database.TransactionManager
}

// NewRoleService creates a new role service
func NewRoleService(
	roleRepo RoleRepository,
	permissionRepo PermissionRepository,
	tm database.TransactionManager,
) *RoleService {
	return &RoleService{
		roleRepo:       roleRepo,
		permissionRepo: permissionRepo,
		tm:             tm,
	}
}

// CreateRoleInput represents role creation input
type CreateRoleInput struct {
	Name        string `json:"name" validate:"required,min=2,max=100"`
	Description string `json:"description" validate:"max=500"`
}

// UpdateRoleInput represents role update input
type UpdateRoleInput struct {
	Name        string `json:"name" validate:"min=2,max=100"`
	Description string `json:"description" validate:"max=500"`
}

// AssignPermissionInput represents permission assignment input
type AssignPermissionInput struct {
	PermissionID string `json:"permission_id" validate:"required,uuid"`
}

// AssignRoleInput represents role assignment input
type AssignRoleInput struct {
	RoleID string `json:"role_id" validate:"required,uuid"`
}

// RoleResponse represents role in API responses
type RoleResponse struct {
	ID          uuid.UUID            `json:"id"`
	TenantID    uuid.UUID            `json:"tenant_id"`
	Name        string               `json:"name"`
	Description string               `json:"description,omitempty"`
	IsSystem    bool                 `json:"is_system"`
	Permissions []PermissionResponse `json:"permissions,omitempty"`
}

// PermissionResponse represents permission in API responses
type PermissionResponse struct {
	ID          uuid.UUID `json:"id"`
	Resource    string    `json:"resource"`
	Action      string    `json:"action"`
	Description string    `json:"description,omitempty"`
}

// Create creates a new role
func (s *RoleService) Create(ctx context.Context, tenantID uuid.UUID, input CreateRoleInput) (*RoleResponse, error) {
	if err := validation.Struct(input); err != nil {
		return nil, err
	}

	var role *models.Role

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		// Check if role already exists
		existing, err := s.roleRepo.GetByName(ctx, tenantID, input.Name)
		if err == nil && existing != nil {
			return models.ErrRoleAlreadyExists
		}

		role = &models.Role{
			TenantID:    tenantID,
			Name:        input.Name,
			Description: input.Description,
			IsSystem:    false,
		}

		if err := s.roleRepo.Create(ctx, role); err != nil {
			return fmt.Errorf("failed to create role: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(role), nil
}

// GetByID retrieves a role by ID
func (s *RoleService) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*RoleResponse, error) {
	role, err := s.roleRepo.GetByID(ctx, tenantID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrRoleNotFound
		}
		return nil, fmt.Errorf("failed to get role: %w", err)
	}
	return s.toResponse(role), nil
}

// List retrieves all roles for a tenant
func (s *RoleService) List(ctx context.Context, tenantID uuid.UUID) ([]RoleResponse, error) {
	roles, err := s.roleRepo.List(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list roles: %w", err)
	}

	responses := make([]RoleResponse, len(roles))
	for i, role := range roles {
		responses[i] = *s.toResponse(&role)
	}
	return responses, nil
}

// Update updates a role
func (s *RoleService) Update(ctx context.Context, tenantID, id uuid.UUID, input UpdateRoleInput) (*RoleResponse, error) {
	if err := validation.Struct(input); err != nil {
		return nil, err
	}

	var role *models.Role

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		var err error
		role, err = s.roleRepo.GetByID(ctx, tenantID, id)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return models.ErrRoleNotFound
			}
			return fmt.Errorf("failed to get role: %w", err)
		}

		if role.IsSystem {
			return models.ErrCannotDeleteSystemRole
		}

		if input.Name != "" {
			role.Name = input.Name
		}
		if input.Description != "" {
			role.Description = input.Description
		}

		if err := s.roleRepo.Update(ctx, role); err != nil {
			return fmt.Errorf("failed to update role: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(role), nil
}

// Delete deletes a role
func (s *RoleService) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		role, err := s.roleRepo.GetByID(ctx, tenantID, id)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return models.ErrRoleNotFound
			}
			return fmt.Errorf("failed to get role: %w", err)
		}

		if role.IsSystem {
			return models.ErrCannotDeleteSystemRole
		}

		if err := s.roleRepo.Delete(ctx, tenantID, id); err != nil {
			return fmt.Errorf("failed to delete role: %w", err)
		}
		return nil
	})
}

// AssignPermission assigns a permission to a role
func (s *RoleService) AssignPermission(ctx context.Context, tenantID, roleID uuid.UUID, input AssignPermissionInput) (*RoleResponse, error) {
	if err := validation.Struct(input); err != nil {
		return nil, err
	}

	permissionID, _ := uuid.Parse(input.PermissionID)
	var role *models.Role

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		var err error
		// Verify role exists
		role, err = s.roleRepo.GetByID(ctx, tenantID, roleID)
		if err != nil {
			return models.ErrRoleNotFound
		}

		// Verify permission exists
		_, err = s.permissionRepo.GetByID(ctx, permissionID)
		if err != nil {
			return models.ErrPermissionNotFound
		}

		if err := s.roleRepo.AssignPermission(ctx, roleID, permissionID); err != nil {
			return fmt.Errorf("failed to assign permission: %w", err)
		}

		// Refetch role with permissions
		role, _ = s.roleRepo.GetByID(ctx, tenantID, roleID)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(role), nil
}

// RemovePermission removes a permission from a role
func (s *RoleService) RemovePermission(ctx context.Context, tenantID, roleID, permissionID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		// Verify role exists
		_, err := s.roleRepo.GetByID(ctx, tenantID, roleID)
		if err != nil {
			return models.ErrRoleNotFound
		}

		if err := s.roleRepo.RemovePermission(ctx, roleID, permissionID); err != nil {
			return fmt.Errorf("failed to remove permission: %w", err)
		}
		return nil
	})
}

// AssignToUser assigns a role to a user
func (s *RoleService) AssignToUser(ctx context.Context, tenantID, userID, roleID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		// Verify role exists
		_, err := s.roleRepo.GetByID(ctx, tenantID, roleID)
		if err != nil {
			return models.ErrRoleNotFound
		}

		if err := s.roleRepo.AssignToUser(ctx, tenantID, userID, roleID); err != nil {
			return fmt.Errorf("failed to assign role: %w", err)
		}
		return nil
	})
}

// RemoveFromUser removes a role from a user
func (s *RoleService) RemoveFromUser(ctx context.Context, tenantID, userID, roleID uuid.UUID) error {
	if err := s.roleRepo.RemoveFromUser(ctx, tenantID, userID, roleID); err != nil {
		return fmt.Errorf("failed to remove role: %w", err)
	}
	return nil
}

// GetUserRoles returns roles for a user
func (s *RoleService) GetUserRoles(ctx context.Context, tenantID, userID uuid.UUID) ([]RoleResponse, error) {
	roles, err := s.roleRepo.GetByUserID(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}

	responses := make([]RoleResponse, len(roles))
	for i, role := range roles {
		responses[i] = *s.toResponse(&role)
	}
	return responses, nil
}

// toResponse converts role model to response
func (s *RoleService) toResponse(role *models.Role) *RoleResponse {
	response := &RoleResponse{
		ID:          role.ID,
		TenantID:    role.TenantID,
		Name:        role.Name,
		Description: role.Description,
		IsSystem:    role.IsSystem,
	}

	if role.Permissions != nil {
		response.Permissions = make([]PermissionResponse, len(role.Permissions))
		for i, p := range role.Permissions {
			response.Permissions[i] = PermissionResponse{
				ID:          p.ID,
				Resource:    p.Resource,
				Action:      p.Action,
				Description: p.Description,
			}
		}
	}

	return response
}
