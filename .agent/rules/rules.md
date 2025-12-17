---
trigger: always_on
---

# Quester AI Agent Rules

> **Enterprise-grade multi-tenant gamified learning platform with 9 domain modules. Go backend (Modular Monolith) + React Native frontend (Expo).**

---

## ��� CRITICAL RULES (NEVER VIOLATE)

### 1. Multi-Tenancy is MANDATORY
**ALL database queries MUST filter by `TenantID`.** This is the single most important security requirement.

```go
// ✅ CORRECT
db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&model)

// ❌ WRONG - NEVER DO THIS
db.Where("id = ?", id).First(&model)
```

### 2. Security First
- **NEVER** log passwords, tokens, API keys, or PII
- **ALWAYS** validate/sanitize ALL user inputs (client + server)
- **ALWAYS** use parameterized queries (GORM)
- **NEVER** expose internal error details to clients
- Hash passwords with bcrypt (cost 12+)

### 3. Type Safety
- **NO** `any` type in TypeScript
- **NO** untyped function parameters in Go
- **ALWAYS** define explicit return types

### 4. Error Handling
- **Go**: Always return errors, NEVER panic for expected errors
- **TypeScript**: Always try-catch async operations
- Wrap errors with context: `fmt.Errorf("failed to create: %w", err)`

### 5. Context Propagation
Pass `context.Context` as the FIRST parameter in all Go functions.

### 6. Module Isolation
- **Backend**: Modules CANNOT import other modules directly
- **Frontend**: Features cannot import other features
- Use `shared/` or interfaces for cross-cutting concerns

---

## ���️ Architecture Reference

### Project Structure
```
quester/
├── server/                      # Go Backend
│   ├── cmd/api/                 # Main entrypoint
│   ├── internal/
│   │   ├── shared/              # Shared kernel (middleware, utils, payments)
│   │   └── modules/             # 9 Domain Modules
│   └── pkg/                     # Public libraries
├── client/                      # React Native Frontend
│   ├── app/                     # Expo Router pages
│   ├── core/                    # Shared framework (api, hooks, middleware)
│   ├── domain/                  # 9 Feature Modules
│   └── components/ui/           # Shared UI primitives
├── tests/                       # All tests (server/, client/)
└── settings/                    # Infrastructure (docker, nginx, scripts)
```

### 9 Domain Modules

| Module | Path | Description | Key Entities |
|--------|------|-------------|--------------|
| **iam** | `modules/iam` | Auth & Roles/Permissions | User, Role, Permission, Session |
| **quest** | `modules/quest` | Quest Management | Quest, Step, Enrollment, Progress |
| **gamification** | `modules/gamification` | XP, Badges, Leaderboards | XP, Level, Badge, Leaderboard |
| **lms** | `modules/lms` | Courses, Lessons | Course, Lesson, Assessment, Certificate |
| **social** | `modules/social` | Feed, Posts, Comments | Post, Comment, Like, Follow |
| **streaming** | `modules/streaming` | Live & VOD Video | Stream, VOD, Recording |
| **marketplace** | `modules/marketplace` | Shopping, Classifieds | Product, Order, Listing |
| **messaging** | `modules/messaging` | Chat & DMs | Conversation, Message |
| **notification** | `modules/notification` | Push, Email, In-App | Notification, Template |

### Tech Stack

| Layer | Technology |
|-------|------------|
| **Backend** | Go 1.24, Fiber v2, GORM, JWT v5, Redis, Prometheus |
| **Frontend** | React Native 0.77, Expo 54, Expo Router v6, NativeWind v4 |
| **Database** | PostgreSQL 18+ (PostGIS), Redis 8+ |
| **Payments** | Razorpay (UPI) |
| **Infra** | Docker, nginx, Grafana, Sentry |

---

## ��� Module Anatomy

Each backend module (`internal/modules/{name}`) is self-contained with:

```
modules/{name}/
├── controllers/      # HTTP Handlers (Fiber)
├── services/         # Business Logic (Usecase layer)
├── repositories/     # Data Access (GORM)
├── models/           # Domain Models & Errors
└── routes/           # Route registration
```

### Inter-Module Communication
1. **Synchronous (Critical)**: Interface injection via `cmd/api`
2. **Asynchronous (Side Effects)**: Redis Pub/Sub Event Bus

---

## ��� Code Standards

### Go Naming
- Exported: `PascalCase` (UserService, CreateUser)
- Unexported: `camelCase` (userRepository, validateInput)
- Files: `snake_case.go` (user_service.go)

### Go Import Order
```go
import (
    // 1. Standard library
    "context"
    "fmt"

    // 2. External packages
    "github.com/google/uuid"

    // 3. Internal packages
    "quester/internal/modules/iam/models"
)
```

### TypeScript Naming
- Components: `PascalCase` (UserCard.tsx)
- Functions/hooks: `camelCase` (fetchUsers, useAuth)
- Types/Interfaces: `PascalCase` (User, CreateUserInput)

### Styling (Frontend)
Use NativeWind (Tailwind CSS):
```tsx
<View className="flex-1 p-4 bg-gray-50">
  <Text className="text-xl font-bold">Title</Text>
</View>
```

---

## ��� Development Workflow

### Feature Implementation Order
1. **Model** → `modules/{name}/models/{name}.go`
2. **Repository** → `modules/{name}/repositories/{name}_repository.go`
3. **Service** → `modules/{name}/services/{name}_service.go`
4. **Controller** → `modules/{name}/controllers/{name}_controller.go`
5. **Routes** → `modules/{name}/routes/routes.go`
6. **Client Types** → `domain/{name}/types/{name}.ts`
7. **Client Service** → `domain/{name}/logic/{name}.service.ts`
8. **Client UI** → `app/{name}.tsx`

### Speckit Workflow
1. **Specify** (`/speckit.specify`) → `specs/*.md`
2. **Plan** (`/speckit.plan`) → `implementation_plan.md`
3. **Implement** (`/speckit.implement`) → Code & Tests
4. **Verify** → `walkthrough.md` with proof

### Git Commit Format
```
feat(quest): add quest step completion
fix(iam): token refresh race condition
docs(readme): update installation
refactor(lms): extract certificate service
```

---

## ��� Data & API Standards

### Data Schema Rules
- **IDs**: UUIDv7 (sortable, time-ordered)
- **Timestamps**: UTC `timestamptz`
- **Currency**: Integer atoms (cents), NEVER float
- **Deletes**: Soft delete (`deleted_at`) for user content

### API Response Format
```json
// Success
{ "success": true, "data": {...}, "meta": {...} }

// Error
{ "success": false, "error": { "code": "RESOURCE_NOT_FOUND", "message": "..." } }
```

---

## ��� Feedback Loop Mandate

**EVERY user action that changes state MUST trigger a visible Toast/Notification** via server-emitted WebSocket events.

The feedback loop:
1. **Action** → User interaction in any module
2. **Logic** → Quest/Gamification Engine processes event
3. **Feedback** → Toast UI triggers visual reward

Example: Completing a quest step triggers:
- XP gain notification
- Badge unlock animation
- Leaderboard update

---

## ✅ Pre-Commit Checklist

- [ ] `tenant_id` filter on ALL database queries
- [ ] Toast notification on state changes
- [ ] Input validation (client + server)
- [ ] Error handling (no panics in Go)
- [ ] No `any` types in TypeScript
- [ ] Context propagation in Go functions
- [ ] No secrets in code
- [ ] Tests pass with 70%+ coverage

---

## ��� Implementation Priorities

**Priority Order:**
1. **Security** - Auth, authorization, input validation, TenantID
2. **Functionality** - Business logic, data persistence, API
3. **Error Handling** - Graceful failures, user-friendly messages
4. **User Experience** - Loading/error states, responsive design
5. **Performance** - Indexes, caching, query optimization
6. **Testing** - Unit tests, integration tests
7. **Documentation** - Comments, API docs

---

## ��� Quick Reference

### Commands
```bash
# Backend
cd server && go run cmd/api/main.go

# Frontend
cd client && npm install && npx expo start

# Tests
cd server && go test ./...
cd client && npm test
```

### Key Files
- `README.md` - Project overview
- `ARCHITECTURE.md` - System design & diagrams
- `CONSTITUTION.md` - Features & principles
- `DEVELOPMENT.md` - Coding standards & workflows

### Domain Glossary
| Term | Definition |
|------|------------|
| **Tenant** | Organization using Quester (data isolated via TenantID) |
| **User** | Registered identity belonging to 1+ Tenants |
| **Quest** | Container of tasks/steps (Linear, Graph, or Set) |
| **Step** | Single unit of work within a Quest |
| **XP** | Experience Points (global or category-scoped) |

---

## ��� Common Mistakes to Avoid

1. **Missing TenantID** - Cross-tenant data leakage
2. **Direct module imports** - Use interfaces or shared/
3. **Logging sensitive data** - Security violation
4. **Using `any` type** - Type safety violation
5. **Ignoring error returns** - Silent failures
6. **Missing feedback loop** - No Toast on state change
7. **Cross-module SQL joins** - Architecture violation
8. **Storing sessions in memory** - Scalability issue (use Redis)
9. **Blocking main thread (RN)** - Use async operations
10. **Float for currency** - Use integer atoms (cents)