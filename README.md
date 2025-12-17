# 🎮 Quester

**Enterprise-grade, multi-tenant gamified learning and community platform.**

[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?style=flat&logo=go)](https://go.dev)
[![React Native](https://img.shields.io/badge/React%20Native-0.77-61DAFB?style=flat&logo=react)](https://reactnative.dev)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16+-336791?style=flat&logo=postgresql)](https://www.postgresql.org)
[![Redis](https://img.shields.io/badge/Redis-7+-DC382D?style=flat&logo=redis)](https://redis.io)
[![CI](https://github.com/keshablive/quester/actions/workflows/backend-ci.yml/badge.svg)](https://github.com/keshablive/quester/actions)

---

## 🚀 Overview

Quester combines gamification, learning, social networking, and commerce into a unified multi-tenant platform with 9 domain modules.

### Key Features

- 🎯 **Quest System** - Gamified tasks with XP rewards
- 📚 **LMS** - Courses, lessons, assessments, certificates
- 🏆 **Gamification** - XP, levels, badges, leaderboards
- 💬 **Social** - Posts, comments, likes, follows
- 🛒 **Marketplace** - Products, cart, orders
- 📺 **Streaming** - Live streams, VOD content
- 💌 **Messaging** - Real-time chat
- 🔔 **Notifications** - Push, email, in-app

---

## 📖 Documentation

| Document | Description |
|----------|-------------|
| [CONSTITUTION.md](CONSTITUTION.md) | Core principles, features, governance |
| [ARCHITECTURE.md](ARCHITECTURE.md) | System design, module structure, diagrams |
| [DEVELOPMENT.md](DEVELOPMENT.md) | Coding standards, workflows, quick reference |
| [settings/README.md](settings/README.md) | Infrastructure & deployment |

---

## 🏗️ Tech Stack

| Layer | Technology |
|-------|------------|
| **Backend** | Go 1.24, Fiber v2, GORM, JWT |
| **Frontend** | React Native 0.77, Expo 54, NativeWind v4 |
| **Database** | PostgreSQL 16+, Redis 7+ |
| **Email** | Resend |
| **Payments** | Razorpay |
| **Auth** | JWT + Google/Apple OAuth |
| **Infra** | Docker, Kubernetes, GitHub Actions |

---

## 🔄 Quick Start

### Prerequisites

- Go 1.24+
- Node.js 20+
- Docker & Docker Compose
- PostgreSQL 16+ & Redis 7+ (or use Docker)

### Option 1: Docker Compose (Recommended)

```bash
# Clone the repository
git clone https://github.com/keshablive/quester.git
cd quester

# Start all services
./settings/scripts/local-dev.sh up

# API available at http://localhost:8080
# Postgres at localhost:5432
# Redis at localhost:6379
```

### Option 2: Manual Setup

```bash
# Clone
git clone https://github.com/keshablive/quester.git
cd quester

# Setup backend
cd server
cp .env.example .env  # Edit with your config
go run cmd/api/main.go

# Setup frontend (in another terminal)
cd client
npm install
npx expo start
```

---

## 🏛️ Domain Modules

| Module | Description | Key Features |
|--------|-------------|--------------|
| **iam** | Identity & Access | JWT auth, roles, permissions, OAuth |
| **quest** | Quest System | Quests, steps, progress, completion |
| **gamification** | Rewards | XP, levels, badges, leaderboards |
| **lms** | Learning | Courses, lessons, assessments, certs |
| **social** | Community | Posts, comments, likes, follows |
| **streaming** | Video | Live streams, VOD, watch progress |
| **marketplace** | Commerce | Products, cart, orders, listings |
| **messaging** | Chat | Conversations, messages, real-time |
| **notification** | Alerts | Push, email, in-app, templates |

---

## 📁 Project Structure

```
quester/
├── server/                 # Go Backend (Modular Monolith)
│   ├── cmd/api/           # Main entrypoint
│   └── internal/
│       ├── modules/       # 9 Domain modules
│       └── shared/        # Cross-cutting concerns
├── client/                 # React Native Frontend
│   ├── app/               # Expo Router pages
│   ├── core/              # Shared framework
│   └── domain/            # 9 Feature modules
├── settings/              # Infrastructure
│   ├── docker/            # Docker Compose
│   ├── k8s/               # Kubernetes manifests
│   └── scripts/           # Build & deploy scripts
└── .github/               # CI/CD workflows
```

---

## 🎯 Core Principles

1. **Multi-Tenancy** - All data scoped by `TenantID`
2. **Modular Monolith** - Domain boundaries, no cross-module imports
3. **Event-Driven** - Redis Pub/Sub for async side effects
4. **Feedback Loop** - Every action triggers Toast notification
5. **Type Safety** - No `any` in TypeScript, explicit Go types

---

## 🚢 Deployment

### Docker

```bash
# Build image
./settings/scripts/build.sh v1.0.0

# Run with Docker Compose
docker-compose -f settings/docker/docker-compose.yml up
```

### Kubernetes

```bash
# Deploy to staging
./settings/scripts/deploy.sh development

# Deploy to production
./settings/scripts/deploy.sh production v1.0.0
```

See [settings/README.md](settings/README.md) for detailed deployment instructions.

---

## 🔐 Environment Variables

Key configuration (see `server/.env.example` for full list):

```bash
# Required
DATABASE_URL=postgres://user:pass@localhost:5432/quester
REDIS_URL=redis://localhost:6379
JWT_SECRET=your-32-char-secret-key

# Email (Resend)
RESEND_API_KEY=re_xxxxx

# OAuth
GOOGLE_CLIENT_ID=xxxxx.apps.googleusercontent.com
APPLE_CLIENT_ID=com.yourcompany.app
```

---

## 🧪 Testing

```bash
# Backend tests
cd server && go test ./... -v

# Frontend tests
cd client && npm test

# With coverage
cd server && go test ./... -coverprofile=coverage.out
```

---

## 🤝 Contributing

1. Create a feature branch from `develop`
2. Follow coding standards in [DEVELOPMENT.md](DEVELOPMENT.md)
3. Ensure all tests pass
4. Submit PR with clear description

---

## 📜 License

Proprietary - All rights reserved.
