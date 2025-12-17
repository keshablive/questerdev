# Quester Development Guide

**Version**: 1.0.0 | **Last Updated**: 2025-12-11

> **Consolidated guide** covering coding standards, workflows, and AI agent instructions.

---

## Table of Contents

- [1. Critical Rules (NEVER VIOLATE)](#1-critical-rules-never-violate)
- [2. Speckit Workflow](#2-speckit-workflow)
- [3. Code Standards](#3-code-standards)
- [4. Development Workflows](#4-development-workflows)
- [5. Testing & Quality](#5-testing--quality)

---

## 1. Critical Rules (NEVER VIOLATE)

### 1.1 Multi-Tenancy (MANDATORY)

Every database query **MUST** filter by `TenantID`. No exceptions.

```go
// ✅ CORRECT
func (r *repo) FindByID(ctx context.Context, tenantID, id uuid.UUID) (*Model, error) {
    return r.db.WithContext(ctx).
        Where("tenant_id = ? AND id = ?", tenantID, id).
        First(&model).Error
}

// ❌ WRONG - Missing TenantID
func (r *repo) FindByID(ctx context.Context, id uuid.UUID) (*Model, error) {
    return r.db.Where("id = ?", id).First(&model).Error
}
```

### 1.2 Security First

- **NEVER** log sensitive data (passwords, tokens, API keys)
- **ALWAYS** validate and sanitize user inputs
- **ALWAYS** use parameterized queries
- **ALWAYS** hash passwords with bcrypt (cost 12+)

### 1.3 Type Safety

- **NO** `any` type in TypeScript
- **NO** untyped function parameters in Go
- **ALWAYS** define explicit return types

### 1.4 Error Handling

**Go**: Always return errors, never panic for expected errors.

```go
// ✅ CORRECT
if err := s.repo.Create(ctx, entity); err != nil {
    return nil, fmt.Errorf("failed to create: %w", err)
}
```

**TypeScript**: Always use try-catch for async operations.

```typescript
try {
  const data = await apiClient.post<User>('/users', input);
  return data;
} catch (error) {
  console.error('Failed:', error);
  throw new Error('Operation failed');
}
```

### 1.5 Context Propagation (Go)

Always pass `context.Context` as the first parameter.

---

## 2. Speckit Workflow

```mermaid
flowchart LR
    A["💡 Idea"] --> B["📋 /speckit.specify"]
    B --> C["📝 /speckit.plan"]
    C --> D["💻 /speckit.implement"]
    D --> E["✅ Verify"]
```

| Stage | Action | Output | Gate |
|-------|--------|--------|------|
| **Specify** | Create specification | `specs/*.md` | No code without approval |
| **Plan** | Create implementation plan | `implementation_plan.md` | Must map to modules |
| **Implement** | Write code | Code + Tests | Follow all rules |
| **Verify** | Test and document | `walkthrough.md` | Tenant isolation verified |

### 2.1 Memory Folder (AI Agents)

The `memory/` folder at project root is the shared context for all AI agents:

| File | Purpose |
|------|---------|
| `AGENT_CONTEXT.md` | Current priorities and state |
| `CHANGELOG.md` | Record of all changes |
| `CODEBASE_MAP.md` | File structure reference |
| `ARCHITECTURE_SNAPSHOT.md` | System design state |
| `DECISIONS.md` | ADR log |

**AI Agent Workflow**:

1. **Start**: Read `memory/AGENT_CONTEXT.md`
2. **During**: Update `memory/CHANGELOG.md` after changes
3. **End**: Update `memory/AGENT_CONTEXT.md` with next priorities

---

## 3. Code Standards

### 3.1 Backend (Go)

**Naming**:

- Exported: `PascalCase` (UserService, CreateUser)
- Unexported: `camelCase` (userRepository, validateInput)
- Files: `snake_case.go` (user_service.go)

**Import Order**:

```go
import (
    // Standard library
    "context"
    "fmt"

    // External
    "github.com/google/uuid"

    // Internal
    "quester/internal/modules/iam/models"
)
```

**Module Paths** (per [ARCHITECTURE.md](ARCHITECTURE.md)):

| Module | Path | Description |
|--------|------|-------------|
| iam | `modules/iam` | Auth & Roles/Permissions |
| quest | `modules/quest` | Quest Management |
| gamification | `modules/gamification` | XP, Badges, Leaderboards |
| lms | `modules/lms` | Courses, Lessons |
| social | `modules/social` | Feed, Posts, Comments |
| streaming | `modules/streaming` | Live & VOD Video |
| marketplace | `modules/marketplace` | Shopping, Classifieds |
| messaging | `modules/messaging` | Chat & DMs |
| notification | `modules/notification` | Push, Email, In-App |

### 3.2 Frontend (TypeScript/React Native)

**Naming**:

- Components: `PascalCase` (UserCard.tsx)
- Functions: `camelCase` (fetchUsers)
- Types: `PascalCase` (User, CreateUserInput)

**Styling (NativeWind v4)**: Use Tailwind `className` - **avoid StyleSheet.create**:

```tsx
// ✅ CORRECT - NativeWind
<View className="flex-1 p-4 bg-gray-50">
  <Text className="text-xl font-bold text-gray-800">Title</Text>
</View>

// ❌ AVOID - StyleSheet
const styles = StyleSheet.create({ container: { flex: 1 } });
```

**Conditional Styles**:

```tsx
<View className={`p-4 ${isActive ? 'bg-purple-500' : 'bg-gray-100'}`}>
  <Text className={isActive ? 'text-white' : 'text-gray-500'}>Label</Text>
</View>
```

**Animation Exception**: Use inline styles only when NativeWind can't handle (e.g., Animated.View interpolations):

```tsx
<Animated.View style={{ transform: [{ translateY }], opacity }} />
```

**Service Pattern**:

```typescript
// domain/iam/logic/user.service.ts
export const userService = {
  async getById(id: string): Promise<User> {
    return apiClient.get<User>(`/api/v1/users/${id}`);
  },
};
```

---

### 3.3 Component Placement Rules

**UI Generation follows a two-layer system:**

| Layer | Path | Purpose | Examples |
|-------|------|---------|----------|
| **Base Primitives** | `core/ui/` | Reusable building blocks | Button, Card, Input, Text |
| **Feature Components** | `domain/{feature}/components/` | Feature-specific UI | QuestCard, UserAvatar |

**Import Patterns:**

```typescript
// Base primitives - barrel import
import { Button, Card, Text } from '@/core/ui';

// Feature components - domain barrel
import { QuestCard } from '@/domain/quest/components';
```

**Rules:**

1. **Flat structure** - No nested folders in `domain/{feature}/components/`
2. **Types separate** - Component types go in `domain/{feature}/types/`
3. **Wildcard exports** - Use `export * from './ComponentName'`
4. **Promotion** - Components used by 2+ features → move to `core/ui/`
5. **Styling** - NativeWind only (no StyleSheet.create)

---

## 4. Development Workflows

### 4.1 New Feature (End-to-End)

1. **Model** → `modules/{name}/models/{name}.go`
2. **Repository** → `modules/{name}/repositories/{name}_repository.go`
3. **Service** → `modules/{name}/services/{name}_service.go`
4. **Controller** → `modules/{name}/controllers/{name}_controller.go`
5. **Routes** → `modules/{name}/routes/routes.go`
6. **Client Types** → `domain/{name}/types/{name}.ts`
7. **Client Service** → `domain/{name}/logic/{name}.service.ts`
8. **Client UI** → `app/{name}.tsx`

### 4.2 Bug Fix

1. Reproduce the bug
2. Identify root cause with `grep_search`
3. Fix with minimal changes
4. Add test to prevent regression
5. Verify multi-tenant isolation

### 4.3 Refactoring

1. Ensure tests exist for affected code
2. Make incremental changes
3. Run tests after each change
4. No behavior changes

---

## 5. Testing & Quality

### 5.1 Test Coverage

- Unit tests: 70%+ coverage
- Integration tests: Critical paths
- E2E tests: User flows

### 5.2 Pre-Commit Checklist

- [ ] `tenant_id` filter on all queries
- [ ] Toast notification on state changes
- [ ] Input validation (client + server)
- [ ] Error handling (no panics)
- [ ] No `any` types
- [ ] Context propagation

### 5.3 Git Conventions

```text
feat(quest): add quest step completion
fix(iam): token refresh race condition
docs(readme): update installation
refactor(lms): extract certificate service
```

## 6. Quick Reference

### 9 Modules at a Glance

| Module | Entities |
|--------|----------|
| iam | User, Role, Permission, Session |
| quest | Quest, Step, Enrollment, Progress |
| gamification | XP, Level, Badge, Leaderboard |
| lms | Course, Lesson, Assessment, Certificate |
| social | Post, Comment, Like, Follow |
| streaming | Stream, VOD, Recording |
| marketplace | Product, Order, Listing |
| messaging | Conversation, Message |
| notification | Notification, Template |

### API Response Format

```json
{ "success": true, "data": {...} }
{ "success": false, "error": { "code": "...", "message": "..." } }
```

---

## Quick Links

- [README.md](README.md) - Project overview
- [ARCHITECTURE.md](ARCHITECTURE.md) - System design
- [CONSTITUTION.md](CONSTITUTION.md) - Features & principles
- [AI Rules](.agent/rules/rules.md) - AI agent instructions
