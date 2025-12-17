package models

import "errors"

// RBAC domain errors
var (
	ErrRoleNotFound           = errors.New("role not found")
	ErrRoleAlreadyExists      = errors.New("role already exists")
	ErrRoleAlreadyAssigned    = errors.New("role already assigned to user")
	ErrRoleNotAssigned        = errors.New("role not assigned to user")
	ErrPermissionNotFound     = errors.New("permission not found")
	ErrPermissionDenied       = errors.New("permission denied")
	ErrCannotDeleteSystemRole = errors.New("cannot delete system role")
)
