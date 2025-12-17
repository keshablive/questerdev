# Contributing to Quester

Thank you for your interest in contributing to Quester! This document provides guidelines and instructions for contributing.

## Code of Conduct

Be respectful, constructive, and professional in all interactions.

## Getting Started

### Prerequisites

- Go 1.24+
- Node.js 20+
- Docker & Docker Compose
- Git

### Setup

```bash
# Clone the repository
git clone https://github.com/keshablive/quester.git
cd quester

# Install dependencies
make deps

# Start development services
make dev-up

# Run the API
make api

# In another terminal, run the client
make client
```

## Development Workflow

### 1. Create a Feature Branch

```bash
git checkout develop
git pull origin develop
git checkout -b feature/your-feature-name
```

### 2. Make Changes

Follow the coding standards in [DEVELOPMENT.md](DEVELOPMENT.md).

**Key rules:**

- All database queries MUST include `TenantID` filter
- No `any` types in TypeScript
- All Go functions that access data need `context.Context`
- Every state change triggers a Toast notification

### 3. Write Tests

```bash
# Run tests
make test

# Run with coverage
make test-backend-coverage
```

### 4. Lint Your Code

```bash
# Run all linters
make lint

# Fix auto-fixable issues
make lint-fix
```

### 5. Commit Changes

Use conventional commit messages:

```
feat(module): add new feature
fix(module): fix bug description
docs(readme): update installation
refactor(module): restructure code
test(module): add unit tests
chore(deps): update dependencies
```

Examples:

- `feat(quest): add step completion animation`
- `fix(iam): resolve token refresh race condition`
- `docs(api): add marketplace endpoints`

### 6. Create Pull Request

1. Push your branch: `git push origin feature/your-feature-name`
2. Open a PR against `develop` branch
3. Fill in the PR template
4. Request review from maintainers

## Project Structure

```
quester/
├── server/                 # Go Backend
│   ├── cmd/api/           # Main entrypoint
│   └── internal/
│       ├── modules/       # Domain modules (9 total)
│       │   └── {module}/
│       │       ├── controllers/
│       │       ├── services/
│       │       ├── repositories/
│       │       ├── models/
│       │       └── routes/
│       └── shared/        # Cross-cutting concerns
├── client/                 # React Native Frontend
│   ├── app/               # Expo Router pages
│   ├── core/              # Shared framework
│   └── domain/            # Feature modules (9 total)
└── settings/              # Infrastructure
```

## Coding Standards

### Go (Backend)

```go
// ✅ Good: Context first, TenantID filter
func (s *Service) GetItem(ctx context.Context, tenantID, itemID uuid.UUID) (*Item, error) {
    return s.repo.FindByID(ctx, tenantID, itemID)
}

// ❌ Bad: Missing context, missing tenant filter
func (s *Service) GetItem(itemID uuid.UUID) (*Item, error) {
    return s.repo.FindByID(itemID)
}
```

### TypeScript (Frontend)

```typescript
// ✅ Good: Explicit types
interface User {
  id: string;
  name: string;
}

function getUser(id: string): Promise<User> {
  return api.get(`/users/${id}`);
}

// ❌ Bad: Using 'any'
function getUser(id: any): any {
  return api.get(`/users/${id}`);
}
```

## Module Guidelines

### Adding a New Feature

1. **Backend**: Follow the module structure
   - Model → Repository → Service → Controller → Routes

2. **Frontend**: Follow the feature-sliced design
   - Types → Service → Hooks → Components → Screens

3. **Events**: Publish events for cross-module effects

   ```go
   events.Publish(ctx, events.EventName, tenantID, data)
   ```

4. **Feedback Loop**: Add Toast notification

   ```go
   // Server emits WebSocket event
   // Client shows Toast via notification subscriber
   ```

### Inter-Module Communication

- **DO**: Use the event bus for async side effects
- **DO**: Use interfaces for synchronous dependencies
- **DON'T**: Import one module directly into another

## Testing Guidelines

### Backend

```go
func TestService_Method(t *testing.T) {
    t.Run("should do something", func(t *testing.T) {
        // Arrange
        // Act
        // Assert
    })
    
    t.Run("should handle error", func(t *testing.T) {
        // ...
    })
}
```

### Frontend

```typescript
describe('Component', () => {
  it('should render correctly', () => {
    // ...
  });
  
  it('should handle user interaction', () => {
    // ...
  });
});
```

## Documentation

- Update API documentation when adding/modifying endpoints
- Add JSDoc comments for complex functions
- Update CHANGELOG.md for notable changes

## Review Process

1. CI must pass (tests, lint, build)
2. At least one maintainer approval required
3. Address all review comments
4. Squash commits before merging

## Release Process

1. Version bump in package.json and relevant files
2. Update CHANGELOG.md
3. Create release PR to `main`
4. Tag release after merge

## Questions?

- Check existing issues and discussions
- Create a new issue for bugs or feature requests
- Reach out to maintainers

Thank you for contributing! 🎮
