# Changelog

> All notable changes to the Quester project are documented here.  
> Format: `[DATE] [AGENT] - Description`

---

## 2025-12-15

### Client Reinstallation (Fresh Expo + NativeWind)

**Agent**: Antigravity AI

#### Changed

- **Backed Up Old Client**: Saved to `settings/backups/client-backup-20251215/`
- **Fresh Expo Installation**: Created new Expo SDK 54 project with tabs template
- **NativeWind v4 Configured**: Proper metro, babel, and tailwind configuration
- **Dependencies Installed**: nativewind, tailwindcss, @tanstack/react-query, zustand, react-native-mmkv, expo-secure-store, expo-local-authentication

#### Verified

- Web rendering works (no longer blank)
- TypeScript passes with 0 errors
- Default tabs template functional

---

### TypeScript Error Fixes

**Agent**: Antigravity AI

#### Fixed

- **useAuth.ts Null Checks**: Added proper null guards for `secureStorage` and `LocalAuthentication`
  - These modules are dynamically imported and null on web platform
  - Fixed 12 TypeScript errors (TS18047: 'X' is possibly 'null')
  - All biometric and secure storage operations now properly check for null

---

### Client Architecture Refactoring

**Agent**: Antigravity AI

#### Changed

- **UI Components Migration**: Moved 16 components from `components/ui/` to `core/ui/`
- **NativeWind Conversion**: Converted 21 files from `StyleSheet.create` to NativeWind `className`
  - Quest components (8), Quest screens (4), Notification (2), Core UI (6), App.tsx
- **Code Placement**: Moved `offlineCache.ts` from `core/utils/` to `domain/quest/utils/`
- **Barrel Exports**: Created `core/index.ts` and `core/ui/index.ts` for cleaner imports
- **useAuth Consolidation**: `domain/iam/hooks/useAuth.ts` now re-exports from `core/hooks/useAuth`

#### Documentation Updated

- `ARCHITECTURE.md` - Updated client directory structure
- `memory/CODEBASE_MAP.md` - Updated core/ui and domain module structure

---

### Messaging Frontend

**Agent**: Antigravity AI

#### Added

- `messagingService.ts` (List, Get, Send, MarkRead)
- `useConversations.ts` (Inbox + WebSocket)
- `useChat.ts` (Chat + WebSocket)
- `ConversationItem.tsx`, `MessageBubble.tsx`, `ChatInput.tsx`
- Screens: Inbox, Chat Room, New Chat

#### Features

- Real-time messaging with WebSockets
- Optimistic UI updates
- Unread count calculation
- User search for new DMs

---

### Social Frontend

**Agent**: Antigravity AI

#### Added

- `userService.ts` (IAM) and `useUser.ts` (Zustand cache)
- `socialService.ts`, `useFeed.ts`, `usePost.ts`
- `Avatar.tsx`, `PostCard.tsx`, `CommentRow.tsx`
- Screens: Feed, Post Details, User Profile
- Optimistic UI updates for likes

#### Features

- Community Feed with pagination
- Post creation
- Like/Comment interactions
- User profiles and Following system

---

### LMS Frontend

**Agent**: Antigravity AI

#### Added

- `lmsService.ts` with 11 API methods
- `useCourses.ts` hook (4 hooks)
- `useLesson.ts` hook (3 hooks)
- 5 components: CourseCard, LessonRow, VideoPlayer, AssessmentQuestion, CertificateCard
- 7 screens: Course list, detail, lesson viewer, assessment, my-courses, certificates

#### Features

- Course browsing with search
- Video lessons with expo-av
- 5 assessment question types
- Progress tracking and certificates

---

### Gamification Dashboard

**Agent**: Antigravity AI

#### Added

- `gamificationService.ts` with 8 API methods
- `useGamification.ts` hook with XP progress calculation
- `badges.tsx` - Earned badges grid screen
- `xp-history.tsx` - XP transaction list with pagination
- Profile "Progress" section with Badges/XP History links

---

### Navigation Integration

**Agent**: Antigravity AI

#### Added

- Tab navigator with 5 tabs (Home, Quests, Learn, Social, Profile)
- Home dashboard with XP bar, stats grid, continue quest, activity feed
- Profile screens (overview, edit, settings, notifications)
- TabIcon, HeaderBell, ComingSoon, SettingsRow components
- Quest routes migrated to `(tabs)/quests/`
- Placeholder screens for Learn and Social

#### Fixed

- `index.ts` to use `expo-router/entry`
- `app.json` with expo-router plugin and scheme

---

### IAM Auth Screens - Full Implementation

**Agent**: Antigravity AI

#### Added

**Backend (OAuth):**

- OAuth DTOs (`GoogleLoginInput`, `AppleLoginInput`) in `auth_service.go`
- `GoogleLogin()` and `AppleLogin()` service methods with user find/create
- OAuth controller endpoints and routes (`/auth/google`, `/auth/apple`)

**Frontend Core:**

- `secureStorage.ts` - Type-safe SecureStore wrapper with token expiry
- `useAuth.ts` - Complete refactor with OAuth, biometric, token refresh
- `useProtectedRoute.ts` - Auth guard hook for protected routes

**Components (5 new):**

- `PasswordStrength.tsx` - 4-criteria password policy indicator
- `OAuthButtons.tsx` - Google/Apple sign-in buttons
- `SessionExpiredModal.tsx` - Re-login modal on session expiry
- `BiometricPrompt.tsx` - Face ID / Fingerprint enable prompt
- `OnboardingCarousel.tsx` - 4-slide welcome experience

**Screens Updated:**

- `WelcomeScreen.tsx` - Now uses OnboardingCarousel
- `LoginScreen.tsx` - Added OAuth, biometric quick login
- `RegisterScreen.tsx` - Added password strength, OAuth

**Navigation:**

- Root layout with auth initialization and SessionExpiredModal
- App layout with `useProtectedRoute()` guard

#### Dependencies

- `expo-secure-store` - Secure token storage
- `expo-local-authentication` - Biometric APIs

---

### Quest Frontend - Full Implementation

**Agent**: Antigravity AI

#### Added

**Backend (Quiz Support):**

- `quest/services/quiz_service.go` - Quiz grading with 70% pass threshold
- `quest/controllers/quiz_controller.go` - GET/POST `/quests/:questId/steps/:stepId/quiz`
- `shared/events/events.go` - Added `EventQuestEnrolled`, `EventQuestAbandoned`
- `notification/subscribers/subscribers.go` - Quest event handlers

**Frontend Types & Services:**

- `domain/quest/types/quest.ts` - Full type definitions matching backend DTOs
- `domain/quest/services/questService.ts` - API client with all quest operations
- `domain/quest/stores/useQuestStore.ts` - Zustand store with offline support

**UI Primitives:**

- `components/ui/ProgressBar.tsx` - Animated progress indicator
- `components/ui/Badge.tsx` - Type/status badges with variants
- `components/ui/Skeleton.tsx` - Loading shimmer placeholders
- `components/ui/SearchBar.tsx` - Debounced search input
- `components/ui/EmptyState.tsx` - Empty list with icon/message
- `components/ui/ToastOverlay.tsx` - Global toast notifications

**Quest Components (8):**

- QuestCard, QuestFilters, StepListItem, VideoPlayer
- DocumentViewer, QuizView, StepModal, QuestCompleteCelebration

**Screens (4):**

- QuestListScreen, QuestDetailScreen, QuestProgressScreen, MyQuestsScreen

**Navigation:**

- `app/(app)/quests.tsx`, `my-quests.tsx`
- `app/(app)/quest/[id]/index.tsx`, `progress.tsx`

**Offline Support:**

- `core/utils/offlineCache.ts` - MMKV-based caching
- `core/hooks/useNetworkStatus.ts` - NetInfo connectivity hook
- Pending action queue with sync on reconnect

**WebSocket:**

- Quest event handlers in `core/websocket/websocket.ts`
- Toast notifications for enrollment, step completion, quest completion

#### Features

- Browse and search quests with filters
- Quest enrollment and progress tracking
- Step completion with video, document, quiz support
- Quiz grading with retry support
- Quest completion celebration with confetti
- Real-time Toast notifications via WebSocket
- Offline caching and pending action sync

---

### LMS Module Implementation

**Agent**: Antigravity AI

#### Added

- `lms/models/models.go` - 9 models (Course, Lesson, Assessment, Certificate, etc.)
- `lms/repositories/` - 6 repositories
- `lms/services/` - 5 services + DTOs
- `lms/controllers/` - 5 controllers
- `lms/routes/routes.go` - All API endpoints
- `lms/subscribers/subscribers.go` - Certificate issuance subscriber

---

### Streaming Module Implementation

**Agent**: Antigravity AI

#### Added

- `streaming/models/models.go` - 5 models (Streamer, Stream, VOD, Recording, WatchProgress)
- `streaming/repositories/` - 4 repositories
- `streaming/services/` - 2 services + DTOs
- `streaming/controllers/` - 3 controllers
- `streaming/routes/routes.go` - All API endpoints

---

### Social Module Implementation

**Agent**: Antigravity AI

#### Added

- `social/models/models.go` - 4 models (Post, Comment, Like, Follow)
- `social/repositories/` - 4 repositories
- `social/services/` - 4 services + DTOs
- `social/controllers/` - 4 controllers
- `social/routes/routes.go` - All API endpoints

---

### Marketplace Module Implementation

**Agent**: Antigravity AI

#### Added

- `marketplace/models/models.go` - 6 models (Product, Order, Cart, Listing, etc.)
- `marketplace/repositories/` - 4 repositories
- `marketplace/services/` - 4 services + DTOs
- `marketplace/controllers/` - 4 controllers
- `marketplace/routes/routes.go` - All API endpoints

---

### Messaging Module Implementation

**Agent**: Antigravity AI

#### Added

- `messaging/models/models.go` - 3 models (Conversation, Participant, Message)
- `messaging/repositories/` - 2 repositories
- `messaging/services/` - 2 services + DTOs
- `messaging/controllers/` - 2 controllers
- `messaging/routes/routes.go` - All API endpoints

---

## 2025-12-12

### Gamification & Notification Modules

**Agent**: Antigravity AI

- Gamification module (XP, Levels, Badges, Leaderboards)
- Notification module (In-app, WebSocket Toasts)
- Event-driven integration between modules

---

## 2025-12-11

### IAM Auth Flow Implementation

**Agent**: Antigravity AI

- Password reset token model
- Session CRUD with TenantID
- Auth service (register, login, logout, refresh, password reset)
- 7 HTTP endpoints with proper error handling

### Foundational Infrastructure

**Agent**: Antigravity AI

- Backend Shared Packages (errors, config, logger, validation, jwt, events)
- Frontend Core Utilities (baseService, useQuery, WebSocket manager)
- Initial Project Scaffolding
- Docker configuration (PostgreSQL + Redis)
- AI Agent configuration (.agent/workflows, rules)
- Memory folder structure
