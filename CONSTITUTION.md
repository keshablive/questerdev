# Quester Constitution

**Version**: 3.0.0  
**Ratification Date**: 2025-12-11  
**Status**: Adopted

---

## 📑 Table of Contents

1. [Preamble](#preamble)
2. [Critical Mandates](#critical-mandates)
3. [Platform Overview](#platform-overview)
4. [Domain Architecture](#domain-architecture)
5. [Tech Stack](#tech-stack)
6. [Core Principles](#core-principles)
7. [Code Standards](#code-standards)
8. [Data & API Standards](#data--api-standards)
9. [Development Workflow](#development-workflow)
10. [Quality Gates](#quality-gates)
11. [Governance](#governance)

---

## Preamble

**Quester** is an enterprise-grade, multi-tenant gamified learning and community platform. This Constitution establishes the foundational principles, architectural rules, and coding standards that govern all development activities.

**Constitutional Hierarchy:**

```text
CONSTITUTION.md (This Document)
    ↓
ARCHITECTURE.md (System Design)
    ↓
DEVELOPMENT.md (Coding Standards)
    ↓
.agent/rules/rules.md (AI Agent Rules)
    ↓
memory/ (AI Agent Shared Context)
```

---

## Critical Mandates

> [!CAUTION]
> **These rules are INVIOLABLE. Breaking them constitutes a critical security/architecture breach.**

### 1. Multi-Tenancy is MANDATORY

**ALL** database queries MUST filter by `TenantID`. No exceptions.

```go
// ✅ CORRECT
db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&model)

// ❌ WRONG - SECURITY VIOLATION
db.Where("id = ?", id).First(&model)
```

### 2. Security First

| Rule | Requirement |
|------|-------------|
| Passwords | bcrypt hash (cost 12+) |
| Queries | Parameterized only (GORM) |
| Logs | NEVER log passwords, tokens, API keys, PII |
| Inputs | Validate/sanitize ALL (client + server) |
| Errors | NEVER expose internal details to clients |

### 3. Type Safety

| Language | Rule |
|----------|------|
| TypeScript | NO `any` type |
| Go | NO untyped function parameters |
| Both | ALWAYS define explicit return types |

### 4. Error Handling

**Go**: Always return errors, NEVER panic for expected errors.

```go
if err := s.repo.Create(ctx, entity); err != nil {
    return nil, fmt.Errorf("failed to create: %w", err)
}
```

**TypeScript**: Always try-catch async operations.

```typescript
try {
  const data = await apiClient.post<User>('/users', input);
  return data;
} catch (error) {
  throw new Error('Operation failed');
}
```

### 5. Context Propagation

Pass `context.Context` as the **FIRST** parameter in ALL Go functions.

```go
func (s *Service) Create(ctx context.Context, input Input) (*Entity, error)
```

### 6. Module Isolation

| Layer | Rule |
|-------|------|
| Backend | Modules CANNOT import other modules directly |
| Frontend | Features CANNOT import other features |
| Solution | Use `shared/` or interfaces for cross-cutting concerns |

### 7. Feedback Loop

**EVERY** user action that changes state **MUST** trigger a visible Toast notification via server-emitted WebSocket events.

---

## Platform Overview

Quester integrates:

- 🎮 **Gamification** - XP, Badges, Leaderboards, Tiers
- 📚 **Learning** - Courses, Lessons, Certifications
- 🌐 **Social** - Feed, Posts, Comments, Following
- 🎥 **Streaming** - Live & VOD video
- 🛒 **Commerce** - Marketplace, Property, Classifieds
- 💬 **Messaging** - Real-time chat & DMs
- 🔔 **Notifications** - Push, Email, In-App, SMS

**Core Engine**: Quest Management + Gamification = "Central Nervous System"

---

## Domain Architecture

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
│   ├── core/                    # Shared framework
│   │   ├── ui/                  # Base UI primitives (Button, Card, etc.)
│   │   ├── lib/                 # Utilities (cn, etc.)
│   │   ├── theme/               # Theme configuration
│   │   └── hooks/               # Shared hooks
│   └── domain/                  # 9 Feature Modules
│       └── {feature}/           # Each feature module
│           ├── components/      # Feature-specific UI (flat)
│           ├── logic/           # Services & business logic
│           ├── hooks/           # Feature hooks
│           └── types/           # Feature types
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

### Module Anatomy

Each backend module is self-contained:

```
modules/{name}/
├── controllers/      # HTTP Handlers (Fiber)
├── services/         # Business Logic (Usecase layer)
├── repositories/     # Data Access (GORM)
├── models/           # Domain Models & Errors
└── routes/           # Route registration
```

### Inter-Module Communication

| Type | Use Case | Mechanism |
|------|----------|-----------|
| **Synchronous** | Critical queries | Interface injection via `cmd/api` |
| **Asynchronous** | Side effects | Redis Pub/Sub Event Bus |

```mermaid
sequenceDiagram
    participant User
    participant QuestService
    participant EventBus
    participant GamificationService
    participant NotificationService
    participant Client

    User->>QuestService: Complete Quest Step
    QuestService->>EventBus: Publish("quest.step.completed")
    par Async Processing
        EventBus->>GamificationService: Award XP
        EventBus->>NotificationService: Send Notification
        NotificationService->>Client: 🎉 Toast: "Quest Completed!"
    end
```

---

## Tech Stack

| Layer | Technology | Version |
|-------|------------|---------|
| **Backend** | Go, Fiber v2, GORM, JWT v5 | 1.24 |
| **Frontend** | React Native, Expo, NativeWind | 0.77, 54, v4 |
| **Database** | PostgreSQL (PostGIS) | 18+ |
| **Cache** | Redis | 8+ |
| **Payments** | Razorpay (UPI) | - |
| **Streaming** | RTMP/HLS, nginx-rtmp | - |
| **Monitoring** | Prometheus, Grafana, Sentry | - |
| **Infra** | Docker, nginx | - |

---

## Core Principles

### Principle 1: Code Quality

- Follow Go conventions (gofmt, golint, go vet)
- Follow ESLint/Prettier for React Native
- 70%+ test coverage for business logic
- Functions under 50 lines
- Meaningful variable/function names

### Principle 2: Security First

- Validate/sanitize ALL user inputs (client + server)
- Parameterized queries only
- JWT authentication with proper expiration
- TLS 1.3 for data in transit
- Secrets in environment variables only
- Rate limiting on public endpoints

### Principle 3: Performance

- API response < 200ms p95
- Redis caching for frequent data
- Proper database indexing
- Connection pooling (PostgreSQL, Redis)
- No main thread blocking in React Native
- Pagination max 50 items per page

### Principle 4: Simplicity

- Prefer standard library before dependencies
- YAGNI (You Aren't Gonna Need It)
- No over-engineering for hypothetical future needs
- Composition over inheritance
- Flat directory structures

### Principle 5: Scalability

- Stateless backend services
- Redis for session storage
- Database read replicas for high-read
- Message queues for async processing
- NO session state in memory

### Principle 6: Accessibility

- Accessible labels for interactive elements
- Minimum touch target 44x44 points
- Dynamic font scaling support
- Color contrast ratio 4.5:1 minimum
- Screen reader support

### Principle 7: Documentation

- Document all API endpoints
- Maintain up-to-date README
- Document environment variables
- Inline comments for non-obvious logic
- No TODO without issue tracking

---

## Code Standards

### Go Naming

| Type | Convention | Example |
|------|------------|---------|
| Exported | PascalCase | `UserService`, `CreateUser` |
| Unexported | camelCase | `userRepository`, `validateInput` |
| Files | snake_case | `user_service.go` |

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

| Type | Convention | Example |
|------|------------|---------|
| Components | PascalCase | `UserCard.tsx` |
| Functions/Hooks | camelCase | `fetchUsers`, `useAuth` |
| Types/Interfaces | PascalCase | `User`, `CreateUserInput` |

### Styling (Frontend)

Use NativeWind (Tailwind CSS):

```tsx
<View className="flex-1 p-4 bg-gray-50">
  <Text className="text-xl font-bold">Title</Text>
</View>
```

---

## Data & API Standards

### Data Schema

| Aspect | Standard |
|--------|----------|
| **IDs** | UUIDv7 (sortable, time-ordered) |
| **Timestamps** | UTC `timestamptz` |
| **Currency** | Integer atoms (cents), NEVER float |
| **Deletes** | Soft delete (`deleted_at`) for user content |

### API Response Format

**Success:**

```json
{
  "success": true,
  "data": { ... },
  "meta": { ... }
}
```

**Error:**

```json
{
  "success": false,
  "error": {
    "code": "RESOURCE_NOT_FOUND",
    "message": "User not found",
    "details": {}
  }
}
```

---

## Development Workflow

### Speckit Lifecycle

```
/speckit.specify → /speckit.clarify → /speckit.plan → /speckit.tasks → /speckit.implement → /speckit.review
```

| Stage | Output | Gate |
|-------|--------|------|
| Specify | `specs/*.md` | No code without approval |
| Plan | `implementation_plan.md` | Must map to modules |
| Tasks | `task.md` | Each task testable |
| Implement | Code + Tests | Follow all rules |
| Verify | `walkthrough.md` | Tenant isolation verified |

### Feature Implementation Order

**Backend:**

1. Model → `modules/{name}/models/{name}.go`
2. Repository → `modules/{name}/repositories/{name}_repository.go`
3. Service → `modules/{name}/services/{name}_service.go`
4. Controller → `modules/{name}/controllers/{name}_controller.go`
5. Routes → `modules/{name}/routes/routes.go`

**Frontend:**
6. Types → `domain/{name}/types/{name}.ts`
7. Service → `domain/{name}/logic/{name}.service.ts`
8. UI → `app/{name}.tsx`

### Git Commit Format

```
feat(quest): add quest step completion
fix(iam): token refresh race condition
docs(readme): update installation
refactor(lms): extract certificate service
```

---

## Quality Gates

### Pre-Commit Checklist

- [ ] `tenant_id` filter on ALL database queries
- [ ] Toast notification on state changes
- [ ] Input validation (client + server)
- [ ] Error handling (no panics in Go)
- [ ] No `any` types in TypeScript
- [ ] Context propagation in Go functions
- [ ] No secrets in code
- [ ] Tests pass with 70%+ coverage

### Implementation Priorities

1. **Security** - Auth, authorization, input validation, TenantID
2. **Functionality** - Core logic, data persistence, API
3. **Error Handling** - Graceful failures, user-friendly messages
4. **User Experience** - Loading/error states, responsive design
5. **Performance** - Indexes, caching, query optimization
6. **Testing** - Unit tests, integration tests
7. **Documentation** - Comments, API docs

---

## Governance

### Amendment Procedure

1. Propose changes via pull request
2. Discuss in team code review
3. Require team consensus for principle changes
4. Update version number
5. Update ratification date

### Versioning Policy

| Change Type | Version Bump |
|-------------|--------------|
| Backward incompatible | MAJOR |
| New principles added | MINOR |
| Clarifications/typos | PATCH |

### Compliance Review

- Review constitution during feature planning
- Validate adherence during code review
- Document exceptions with justification
- Re-assess quarterly or after major incidents

---

## Domain Glossary

| Term | Definition |
|------|------------|
| **Tenant** | Organization using Quester (data isolated via TenantID) |
| **User** | Registered identity belonging to 1+ Tenants |
| **Quest** | Container of tasks/steps (Linear, Graph, or Set) |
| **Step** | Single unit of work within a Quest |
| **XP** | Experience Points (global or category-scoped) |
| **Feedback Loop** | Action → Logic → Toast notification cycle |

---

## Quick Commands

```bash
# Backend
cd server && go run cmd/api/main.go

# Frontend
cd client && npm install && npx expo start

# Tests
cd server && go test ./...
cd client && npm test
```

---

**This Constitution is the supreme governing document for all Quester development.**
