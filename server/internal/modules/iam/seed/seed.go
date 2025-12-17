package seed

import (
	"context"
	"fmt"

	"quester/internal/modules/iam/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Default roles
var DefaultRoles = []string{
	"Admin",
	"Moderator",
	"Instructor",
	"Player",
	"Partner",
}

// Resources (9 modules)
var Resources = []string{
	"iam",
	"quest",
	"gamification",
	"lms",
	"social",
	"streaming",
	"marketplace",
	"messaging",
	"notification",
}

// Actions (CRUD)
var Actions = []string{
	"create",
	"read",
	"update",
	"delete",
}

// Role permission matrix
var RolePermissions = map[string]map[string][]string{
	"Admin": {
		"iam":          {"create", "read", "update", "delete"},
		"quest":        {"create", "read", "update", "delete"},
		"gamification": {"create", "read", "update", "delete"},
		"lms":          {"create", "read", "update", "delete"},
		"social":       {"create", "read", "update", "delete"},
		"streaming":    {"create", "read", "update", "delete"},
		"marketplace":  {"create", "read", "update", "delete"},
		"messaging":    {"create", "read", "update", "delete"},
		"notification": {"create", "read", "update", "delete"},
	},
	"Moderator": {
		"iam":          {"read"},
		"quest":        {"read", "update"},
		"gamification": {"read"},
		"lms":          {"read"},
		"social":       {"create", "read", "update", "delete"},
		"streaming":    {"read", "update", "delete"},
		"marketplace":  {"read", "update"},
		"messaging":    {"read"},
		"notification": {"read"},
	},
	"Instructor": {
		"iam":          {"read"},
		"quest":        {"create", "read", "update", "delete"},
		"gamification": {"read"},
		"lms":          {"create", "read", "update", "delete"},
		"social":       {"create", "read", "update"},
		"streaming":    {"create", "read", "update"},
		"marketplace":  {"create", "read"},
		"messaging":    {"create", "read"},
		"notification": {"read"},
	},
	"Player": {
		"iam":          {"read"},
		"quest":        {"read"},
		"gamification": {"read"},
		"lms":          {"read"},
		"social":       {"create", "read", "update"},
		"streaming":    {"read"},
		"marketplace":  {"create", "read"},
		"messaging":    {"create", "read"},
		"notification": {"read"},
	},
	"Partner": {
		"iam":          {"read"},
		"quest":        {"read"},
		"gamification": {"read"},
		"lms":          {"read"},
		"social":       {"read"},
		"streaming":    {"read"},
		"marketplace":  {"create", "read", "update", "delete"},
		"messaging":    {"read"},
		"notification": {"read"},
	},
}

// SeedPermissions creates all permissions in the database
func SeedPermissions(ctx context.Context, db *gorm.DB) error {
	for _, resource := range Resources {
		for _, action := range Actions {
			permission := &models.Permission{
				Resource:    resource,
				Action:      action,
				Description: fmt.Sprintf("Can %s %s", action, resource),
			}
			if err := db.WithContext(ctx).FirstOrCreate(permission, models.Permission{
				Resource: resource,
				Action:   action,
			}).Error; err != nil {
				return fmt.Errorf("failed to seed permission %s:%s: %w", resource, action, err)
			}
		}
	}
	return nil
}

// SeedRolesForTenant creates default roles for a tenant
func SeedRolesForTenant(ctx context.Context, db *gorm.DB, tenantID uuid.UUID) error {
	for _, roleName := range DefaultRoles {
		// Create role
		role := &models.Role{
			TenantID:    tenantID,
			Name:        roleName,
			Description: fmt.Sprintf("Default %s role", roleName),
			IsSystem:    true,
		}
		if err := db.WithContext(ctx).FirstOrCreate(role, models.Role{
			TenantID: tenantID,
			Name:     roleName,
		}).Error; err != nil {
			return fmt.Errorf("failed to seed role %s: %w", roleName, err)
		}

		// Assign permissions
		perms := RolePermissions[roleName]
		for resource, actions := range perms {
			for _, action := range actions {
				var permission models.Permission
				if err := db.WithContext(ctx).Where("resource = ? AND action = ?", resource, action).First(&permission).Error; err != nil {
					continue
				}
				// Assign permission to role
				db.WithContext(ctx).Exec(
					"INSERT INTO role_permissions (role_id, permission_id) VALUES (?, ?) ON CONFLICT DO NOTHING",
					role.ID, permission.ID,
				)
			}
		}
	}
	return nil
}
