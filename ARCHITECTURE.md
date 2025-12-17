# Quester Architecture Reference

**Version**: 1.0.0  
**Last Updated**: 2025-12-11  
**Status**: Adopted

---

## 📑 Table of Contents

- [Project Structure](#1-project-structure)
- [Architectural Drivers](#2-architectural-drivers)
- [High-Level Pattern](#3-high-level-pattern)
- [Backend Architecture](#4-backend-architecture-go)
- [Frontend Architecture](#5-frontend-architecture-react-native)
- [Deployment & Infrastructure](#6-deployment--infrastructure)

---

## 1. Project Structure

```text
quester/
├── server/                      # Go Backend
│   ├── cmd/api/                 # Main entrypoint
│   ├── internal/
│   │   ├── shared/              # Shared kernel (database, redis, middleware, response)
│   │   └── modules/             # 9 Domain Modules
│   │       ├── iam/             # Auth & Roles/Permissions
│   │       ├── quest/           # Quest Management
│   │       ├── gamification/    # XP, Badges, Leaderboards
│   │       ├── lms/             # Courses, Lessons
│   │       ├── social/          # Feed, Posts, Comments
│   │       ├── streaming/       # Live & VOD Video
│   │       ├── marketplace/     # Shopping, Classifieds
│   │       ├── messaging/       # Chat & DMs
│   │       └── notification/    # Push, Email, In-App
│   ├── go.mod                   # Go module file
│   └── .env.example             # Environment template
│
├── client/                      # React Native Frontend (Expo)
│   ├── App.tsx                  # Main app component
│   ├── app/                     # Expo Router pages
│   ├── core/                    # Shared framework
│   │   ├── api/                 # API client
│   │   ├── hooks/               # useAuth, useToast, useQuery
│   │   ├── ui/                  # Shared UI primitives (Avatar, Button, Card, etc.)
│   │   ├── utils/               # Shared utilities (secureStorage)
│   │   └── websocket/           # WebSocket manager
│   ├── domain/                  # 9 Feature Modules
│   │   ├── iam/                 # Auth types, hooks, screens
│   │   ├── quest/               # Quest types, service, store, components, screens
│   │   ├── gamification/        # XP, badges, leaderboards
│   │   ├── lms/                 # Course, lesson types & components
│   │   ├── social/              # Feed, post types & components
│   │   ├── streaming/           # Video types & components
│   │   ├── marketplace/         # Shop types & components
│   │   ├── messaging/           # Chat types & components
│   │   └── notification/        # Notification types & components
│
├── tests/                       # All tests
├── settings/                    # Infrastructure configs
│
├── .agent/                      # AI agent configuration
│   ├── workflows/               # Speckit workflows
│   └── rules/                   # Agent rules
│
├── README.md                    # Entry point
├── ARCHITECTURE.md              # This file
├── CONSTITUTION.md              # Features & principles
└── DEVELOPMENT.md               # Standards & workflows
```

---

## 2. Architectural Drivers

This architecture is designed to satisfy the **Quester Constitution** mandates:

- **Multi-Tenancy**: Strict data isolation per tenant.
- **Scalability**: Horizontally scalable stateless services.
- **Simplicity**: Low cognitive load, defined boundaries.
- **Domain-Driven**: Aligned with Core Features (Quest, LMS, Social).

## 3. High-Level Pattern

We follow a **Client-Server** model with a clear separation of concerns:

- **Backend**: **Modular Monolith** (Go)
  - *Rationale*: Avoids distributed system complexity while enforcing strict domain boundaries to allow future extraction if scaling requires it.
- **Frontend**: **Feature-Sliced Client** (React Native / Expo)
  - *Rationale*: Decouples high-complexity features (Quests, LMS, Streaming) into independent modules to prevent monolithic spaghetti code.

### System Architecture Diagram

```mermaid
flowchart TB
    subgraph Client["📱 React Native Client"]
        App["Expo Router"]
        Features["Feature Modules"]
        Shared["Shared UI"]
        WS["WebSocket Manager"]
    end

    subgraph Backend["🖥️ Go Backend (Modular Monolith)"]
        API["Fiber API Gateway"]
        subgraph Modules["Domain Modules"]
            IAM["IAM (Auth/Roles)"]
            Quest["Quest"]
            Gamification["Gamification"]
            LMS["LMS"]
            Social["Social"]
            Streaming["Streaming"]
            Marketplace["Marketplace"]
            Messaging["Messaging"]
            Notification["Notification"]
        end
        SharedKernel["Shared Kernel"]
        EventBus["Redis Event Bus"]
    end

    subgraph Data["💾 Data Layer"]
        PG[(PostgreSQL + PostGIS)]
        Redis[(Redis)]
        S3[(S3/Firebase Storage)]
    end

    Client <-->|HTTPS/WSS| Backend
    App --> Features
    Features --> Shared
    WS <-.->|Real-time Events| EventBus

    API --> Modules
    Modules --> SharedKernel
    Modules <-.->|Async Events| EventBus
    Modules --> PG
    Modules --> S3
    SharedKernel --> Redis
    EventBus --> Redis
```

## 4. Backend Architecture (Go)

**Style**: Modular Monolith with Event-Driven Communication for side effects.

### Backend Directory Structure

```text
/backend
├── cmd/
│   └── api/                # Main Entrypoint: Wires modules & dependencies
├── internal/
│   ├── shared/             # Kernel: shared code (Logging, Auth Middleware, DB Drivers)
│   └── modules/            # Domain Modules (NO direct inter-module calls preferred)
│       ├── iam/            # Auth & Roles/Permissions Management
│       ├── quest/          # Quest Management
│       ├── gamification/   # XP, Levels, Badges, Leaderboards
│       ├── lms/            # Learning Management (Courses, Lessons)
│       ├── social/         # Feed, Posts, Comments
│       ├── streaming/      # Live & VOD Video Streaming
│       ├── marketplace/    # Shopping, Property & Classifieds
│       ├── messaging/      # Real-time Chat & DMs
│       └── notification/   # Push, Email, In-App Notifications
└── pkg/                    # Public Libraries
```

### Module Anatomy

Each module (e.g., `internal/modules/quest`) is self-contained:

- **Delivery**: HTTP Handlers (Fiber controllers).
- **Usecase**: Business Logic (Service layer).
- **Domain**: Interfaces, Models, and Domain Errors.
- **Repository**: Data Access (PostgreSQL/GORM).

### Inter-Module Communication

1. **Synchronous (Queries/Critical Commands)**: Direct Service Interface method calls.
    - *Rule*: `quest` module defines a `UserProvider` interface. `iam` module implements it. `cmd/api` injects `iam` into `quest`.
2. **Asynchronous (Side Effects)**: Redis Pub/Sub Event Bus.
    - *Flow*: `QuestCompleted` -> **Event Bus** -> `GamificationService` (Grant XP) + `NotificationService` (Push Alert).
    - *Benefit*: High performance, non-blocking feedback loop.

#### Event Flow Diagram

```mermaid
sequenceDiagram
    participant User
    participant QuestHandler
    participant QuestService
    participant EventBus
    participant GamificationService
    participant NotificationService
    participant WebSocket
    participant Client

    User->>QuestHandler: Complete Quest Step
    QuestHandler->>QuestService: CompleteStep(ctx, stepID)
    QuestService->>QuestService: Validate & Update DB
    QuestService->>EventBus: Publish("quest.step.completed", event)
    QuestService-->>QuestHandler: Success Response
    QuestHandler-->>User: 200 OK

    par Async Processing
        EventBus->>GamificationService: Handle Event
        GamificationService->>GamificationService: Award XP + Check Level Up
        GamificationService->>EventBus: Publish("xp.gained", xpEvent)
    and
        EventBus->>NotificationService: Handle Event
        NotificationService->>WebSocket: Push Real-time Update
        WebSocket->>Client: 🎉 Toast: "Quest Step Completed!"
    end
```

### Multi-Tenancy Strategy

- **Middleware**: Extracts `X-Tenant-ID` (or User's Tenant) from request.
- **Context**: Injects `TenantID` into Go `context.Context`.
- **Data Access**: **ALL** GORM queries must explicitly filter by `context.TenantID`.

#### Multi-Tenancy Flow

```mermaid
flowchart LR
    subgraph Request["Incoming Request"]
        Headers["Headers: X-Tenant-ID"]
    end

    subgraph Middleware["Auth Middleware"]
        Extract["Extract TenantID"]
        Inject["Inject into Context"]
    end

    subgraph Handler["Request Handler"]
        GetCtx["ctx.TenantID"]
    end

    subgraph Repository["GORM Repository"]
        Query["WHERE tenant_id = ?"]
        DB[(PostgreSQL)]
    end

    Request --> Middleware
    Extract --> Inject
    Inject --> Handler
    GetCtx --> Repository
    Query --> DB
```

> [!CAUTION]
> **NEVER** query without `tenant_id` filter. This is a critical security requirement.

## 5. Frontend Architecture (React Native)

**Style**: Feature-First / Feature-Sliced Design.

### Frontend Directory Structure

```text
/frontend
├── src/
│   ├── app/                # Navigation Root (Expo Router) - Delegates to Features
│   ├── features/           # Domain Features (Smart Components & Logic)
│   │   ├── auth/           # Authentication screens
│   │   ├── quest/          # Quest management
│   │   │   ├── api/        # Module-specific API endpoints
│   │   │   ├── components/ # Private UI components
│   │   │   ├── screens/    # Public Screens (Exported to 'app/')
│   │   │   └── hooks/      # Business Logic
│   │   ├── gamification/   # XP, badges, leaderboards
│   │   ├── lms/            # Courses and lessons
│   │   ├── social/         # Feed, posts, comments
│   │   ├── streaming/      # Video streaming
│   │   ├── marketplace/    # Shopping and classifieds
│   │   ├── messaging/      # Chat and DMs
│   │   └── notifications/  # Notification center
│   └── shared/             # Cross-cutting Shared UI & Utils (Dumb Components)
```

### Design Principles

- **Colocation**: Everything related to "Quests" stays in `features/quest`.
- **Composition**: Screens in `features` compose local components and `shared/ui`. `app/` mainly handles routing parameters.
- **Feedback Loop Integration**:
  - Global `WebSocketManager` listens for domain events (e.g., "Level Up").
  - Triggers **Toast UI** (Sensory Feedback) overlay regardless of current screen.

## 6. Deployment & Infrastructure

- **Containerization**: Docker multi-stage builds.
- **Orchestration**: Docker Compose (Dev), K8s/ECS (Prod).
- **Database**: Single PostgreSQL instance with Logic Schemas or Row-Level Separation (TenantID column - Chosen Approach).
- **Caching**: Redis for Session handling and Event Bus.
