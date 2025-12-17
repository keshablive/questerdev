# Agent Context

> **Purpose**: Current development context for AI agents  
> **Last Updated**: 2025-12-16

---

## Terminal Configuration

**IMPORTANT**: Always use **Git Bash** for running terminal commands on Windows.

---

## User Decisions (2025-12-16)

| Decision | Choice |
|----------|--------|
| OAuth Priority | After testing |
| Email Provider | Resend |
| Payment Gateway | Razorpay only |
| Deployment | Docker Compose + Kubernetes |
| Testing Strategy | Unit tests first |
| CI/CD | Later |

---

## Current State

### Phase

**BACKEND COMPLETE** ✅ | **FRONTEND COMPLETE** ✅ | **TESTING STARTED** 🟡

### Completion Status

| Area | Status | Notes |
|------|--------|-------|
| Project Structure | ✅ 100% | All folders created |
| Backend - All 9 Modules | ✅ 100% | Models, repos, services, controllers, routes |
| Backend - Event Bus | ✅ 100% | Redis Pub/Sub with subscribers |
| Frontend - IAM | ✅ 100% | Auth, OAuth, biometric, SecureStore |
| Frontend - Quest | ✅ 100% | Offline caching, progress tracking |
| Frontend - Gamification | ✅ 100% | XP, Badges, Leaderboards |
| Frontend - LMS | ✅ 100% | Courses, Lessons, Certificates |
| Frontend - Social | ✅ 100% | Feed, Posts, Comments, Follow |
| Frontend - Messaging | ✅ 100% | Chat, Real-time WebSockets |
| Frontend - Streaming | ✅ 100% | Live/VOD, Watch Progress |
| Frontend - Marketplace | ✅ 100% | Products, Cart, Orders |
| Frontend - Notification | ✅ 100% | Push, Badge, Swipe-to-delete |
| TypeScript | ✅ 0 errors | Verified 2025-12-16 |
| Unit Tests | ✅ All 9 modules | IAM, Quest, Gamification, LMS, Social, Streaming, Marketplace, Messaging, Notification |
| Email Service | ✅ Resend | Password reset emails integrated |
| Docker | ✅ Complete | PostgreSQL + Redis + API |
| Kubernetes | ✅ Complete | Base + Dev/Prod overlays |
| OAuth | ✅ Complete | Google + Apple Sign In |
| CI/CD | ✅ Complete | GitHub Actions + Dependabot |
| Documentation | ✅ Complete | README + API Docs + CHANGELOG |
| Code Quality | ✅ Complete | golangci-lint + ESLint + Prettier |

---

## Priority Queue

### High Priority (Next)

1. **End-to-End Testing** - Physical device testing
2. **Fix Pre-existing Lint Errors** - LMS Skeleton className
3. **OAuth Configuration** - Google/Apple sign-in (deferred)

### Medium Priority

4. **Unit/Integration Tests** - 70%+ coverage target
5. **CI/CD Pipeline** - GitHub Actions setup

### Low Priority

6. **Performance Optimization** - Image caching, lazy loading
7. **Documentation** - API docs, README updates

---

## Recent Completions

- ✅ All Backend Modules (2025-12-14)
- ✅ All Frontend Modules (2025-12-15)
  - IAM, Quest, Gamification, LMS, Social
  - Messaging, Streaming, Marketplace, Notification
- ✅ **Notification Frontend** (2025-12-15)
  - Global badge store (Zustand)
  - Swipe-to-delete with gesture handler
  - Push token registration (Expo Notifications)
  - Date-grouped SectionList

---

## Notes for Next Agent

1. All models have TenantID - maintain this pattern
2. Use Speckit workflows for new features (`/speckit.specify`)
3. Update CHANGELOG.md after significant changes
4. Run `go mod tidy` after adding Go dependencies
5. **Use Git Bash for terminal commands on Windows**
6. Event bus pattern for cross-module communication
7. **All frontend modules are complete** - focus on testing
8. Offline support uses MMKV + NetInfo
9. Push notifications require physical device testing
