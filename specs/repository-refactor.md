# Repository Interface Refactor Specification

## Goal

Decouple business logic (Services) from data access (Repositories) by introducing interfaces and a transaction manager pattern.

## Decisions (Clarified)

1. **Mocking**: Use `mockery` for generating mocks.
2. **Naming**: Interfaces in `services` package (e.g., `UserRepository`), implementations in `repositories` (same name).
3. **Transactions**: Support complex transactions via `TransactionManager`.

## Architecture Pattern

### 1. Unified Transaction Manager

A shared `TransactionManager` interface will allow services to execute atomic operations.

```go
// internal/shared/database/transaction.go
type TransactionManager interface {
    RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
```

### 2. Repository Interfaces (Consumer Layer)

Services define the interfaces they need.

```go
// internal/modules/{module}/services/interfaces.go
package services

import (
    "context"
    "github.com/google/uuid"
    "quester/internal/modules/{module}/models"
)

type UserRepository interface {
    Create(ctx context.Context, entity *models.User) error
    FindByID(ctx context.Context, tenantID, id uuid.UUID) (*models.User, error)
    // ...
}
```

### 3. Repository Implementation (Provider Layer)

Repositories check the context for an active transaction `*gorm.DB`.

```go
// internal/modules/{module}/repositories/user_repository.go
func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
    db := r.db
    // Check for transaction in context
    if tx, ok := database.GetTxFromContext(ctx); ok {
        db = tx
    }
    return db.WithContext(ctx).Create(user).Error
}
```

### 4. Service Changes

Services accept interfaces and the `TransactionManager`.

```go
type UserService struct {
    repo services.UserRepository
    tm   database.TransactionManager
}
```

## Tools

- **Mockery**: Used to generate mocks for unit tests. (Scope: `internal/modules/*/services/mocks`)

## Scope

**Pilot**: IAM Module

- `UserService`, `AuthService`, `RoleService`
- Corresponding Repositories

**Rollout**: All other 8 modules subsequently.
