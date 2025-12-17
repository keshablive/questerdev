# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Complete backend implementation (9 modules)
- Complete frontend implementation (9 modules)
- Unit tests for all backend modules
- Resend email integration for password reset
- Google OAuth and Apple Sign In
- Docker and Kubernetes deployment configurations
- GitHub Actions CI/CD pipelines
- Dependabot for automated dependency updates
- Comprehensive API documentation
- golangci-lint configuration
- ESLint and Prettier configuration

### Security

- Multi-tenant data isolation with TenantID
- JWT authentication with refresh tokens
- OAuth token verification with public key validation
- Bcrypt password hashing (cost 12)

## [1.0.0] - 2024-12-16

### Added

#### Backend (Go)

- **IAM Module**: User registration, login, password reset, OAuth, sessions, roles, permissions
- **Quest Module**: Quest CRUD, steps, enrollments, progress tracking, quiz support
- **Gamification Module**: XP system, levels, badges, leaderboards, event-driven rewards
- **LMS Module**: Courses, lessons, assessments, certificates, video progress
- **Social Module**: Posts, comments, likes, follows, feed algorithm
- **Streaming Module**: Live streams, VOD, streamer applications, watch progress
- **Marketplace Module**: Products, cart, orders, listings
- **Messaging Module**: Conversations, messages, real-time WebSocket
- **Notification Module**: Push, email, in-app, templates, preferences

#### Frontend (React Native)

- **IAM Screens**: Login, register, forgot password, biometric auth
- **Quest Screens**: Discovery, detail, progress, step completion
- **Gamification UI**: XP display, badge showcase, leaderboard
- **LMS UI**: Course catalog, lesson viewer, video player, assessments
- **Social Feed**: Post creation, comments, likes, profile
- **Streaming UI**: Live player, VOD browser, heartbeat tracking
- **Marketplace UI**: Product listing, cart, checkout
- **Messaging UI**: Conversation list, chat interface
- **Notifications**: Push registration, notification center, preferences

#### Infrastructure

- Docker Compose for local development
- Kubernetes manifests with Kustomize overlays
- Multi-stage Dockerfile for optimized images
- GitHub Actions for CI/CD
- PostgreSQL and Redis service dependencies

### Technical

- Modular monolith architecture
- Event-driven communication via Redis Pub/Sub
- Feature-sliced frontend design
- NativeWind for styling
- TanStack Query for server state
- Zustand for client state
- Expo Router for navigation

---

## Version History

| Version | Date | Highlights |
|---------|------|------------|
| 1.0.0 | 2024-12-16 | Initial release with all 9 modules |

---

## Migration Notes

### Upgrading to 1.0.0

This is the initial release. No migration required.

### Database

The application uses GORM's auto-migration. On first run, all required tables will be created automatically.

```bash
# Ensure PostgreSQL and Redis are running
docker-compose -f settings/docker/docker-compose.yml up postgres redis -d

# Run the API (migrations run automatically)
cd server && go run cmd/api/main.go
```

### Environment Variables

See `server/.env.example` for all required environment variables.
