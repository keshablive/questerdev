# Feature: Client Architecture and NativeWind Refactoring

## Overview

Comprehensive refactoring of the client codebase:

1. **NativeWind Full Conversion**: Convert ALL StyleSheet.create usage to NativeWind className
2. **UI Components Migration**: Move `core/ui/` into `core/` and remove empty `components/` folder
3. **Code Placement Audit**: Analyze `core/` vs `domain/` to ensure proper code placement

---

## Analysis Results

### StyleSheet.create Usage (21 files found)

| Location | Count | Files |
|----------|-------|-------|
| `domain/quest/components/` | 8 | QuestCard, StepModal, QuizView, etc. |
| `domain/quest/screens/` | 4 | QuestProgressScreen, QuestListScreen, etc. |
| `domain/notification/` | 2 | NotificationScreen, NotificationItem |
| `core/ui/` | 6 | Badge, Skeleton, ToastOverlay, etc. |
| `App.tsx` | 1 | Root app styles |

### Current Structure

```
client/
├── core/                    # Shared framework
│   ├── api/                 # apiClient (1 file)
│   ├── hooks/               # useAuth, useToast, etc. (5 files)
│   ├── services/            # (1 file)
│   ├── utils/               # (2 files)
│   └── websocket/           # (1 file)
├── core/ui/           # ⚠️ TO MOVE → core/ui/
│   └── (16 files)           # Avatar, Button, Card, etc.
├── domain/                  # 9 Feature Modules
│   ├── {module}/
│   │   ├── components/      # Module-specific components
│   │   ├── hooks/           # Module-specific hooks
│   │   ├── screens/         # Module screens
│   │   ├── services/        # Module API services
│   │   └── types/           # Module types
└── app/                     # Expo Router pages
```

---

## Clarification Questions

### 1. NativeWind Conversion Strategy

**21 files use StyleSheet.create**. How should we handle conversion?

- [ ] **A) Full Conversion**: Convert ALL StyleSheet to className (NativeWind)
- [ ] **B) Hybrid Allowed**: Keep StyleSheet for complex animations/positioning
- [ ] **C) Gradual**: Convert critical paths first, leave others

**Complex styles question**: Some styles like `StyleSheet.absoluteFill` or shadow configurations are complex. Should these:

- [ ] Use NativeWind equivalents (may need config)
- [ ] Stay as inline `style` prop
- [ ] Be extracted to a shared styles utility

---

### 2. UI Components Migration

**Moving `core/ui/` → `core/ui/`**

16 files to move:

- Avatar, Badge, Button, Card, ComingSoon, EmptyState
- HeaderBell, Input, ProgressBar, SearchBar, SettingsRow
- Skeleton, TabIcon, Text, ToastOverlay, index.ts

**Import path changes**: ~50+ files will need import updates from:

```typescript
// FROM: import { Button } from '@/core/ui/Button'
// TO:   import { Button } from '@/core/ui/Button'
```

**Confirm:**

- [ ] Proceed with moving to `core/ui/`
- [ ] Update all imports automatically
- [ ] Delete empty `components/` folder after

---

### 3. Core vs Domain Code Audit

**Current core/ contents:**

- `api/apiClient.ts` - API client (shared) ✅
- `hooks/useAuth.ts` - Auth state (shared) ✅
- `hooks/useToast.ts` - Toast notifications (shared) ✅
- `hooks/useQuery.ts` - Data fetching hook (shared) ✅
- `hooks/useNetworkStatus.ts` - Network state (shared) ✅
- `hooks/useProtectedRoute.ts` - Route protection (shared) ✅
- `utils/offlineCache.ts` - Quest offline cache ⚠️ (domain-specific?)
- `utils/secureStorage.ts` - Secure storage (shared) ✅
- `websocket/websocket.ts` - WebSocket manager (shared) ✅

**Questions:**

**3a) `offlineCache.ts`** - This caches Quest data specifically. Should it:

- [ ] Stay in `core/utils/` (generic utility pattern)
- [ ] Move to `domain/quest/utils/` (quest-specific)
- [ ] Be generalized to support any domain's offline caching

**3b) Domain hooks analysis needed?**
Some domain hooks might be reusable:

- `domain/iam/hooks/useUser.ts` - Could this be shared?
- Should I audit ALL domain hooks for potential core promotion?

- [ ] Yes, audit all domain hooks
- [ ] No, current core/ is sufficient

**3c) Domain services pattern**:
Each domain has its own `services/` folder. Should there be:

- [ ] Keep as-is (each domain manages its API)
- [ ] Create `core/services/baseService.ts` with shared patterns

---

### 4. Barrel Exports

After reorganization, should we update barrel exports?

```typescript
// core/index.ts - export all shared utilities
export * from './api';
export * from './hooks';
export * from './ui';
export * from './utils';
```

- [ ] Yes, create comprehensive barrel exports
- [ ] No, keep individual imports

---

## Proposed Final Structure

```
client/
├── core/                    # Shared framework
│   ├── api/                 # API client
│   ├── hooks/               # Shared hooks
│   ├── ui/                  # ✨ NEW: UI primitives (moved from components/)
│   ├── services/            # Shared services
│   ├── utils/               # Shared utilities
│   └── websocket/           # WebSocket manager
├── domain/                  # 9 Feature Modules (unchanged)
│   ├── iam/
│   ├── quest/
│   ├── gamification/
│   ├── lms/
│   ├── social/
│   ├── streaming/
│   ├── marketplace/
│   ├── messaging/
│   └── notification/
└── app/                     # Expo Router pages
```

---

## Summary of Work Required

| Task | Effort | Files Affected |
|------|--------|----------------|
| NativeWind conversion | High | ~21 files |
| Move components/ui → core/ui | Medium | 16 files + 50+ imports |
| Delete empty components/ | Low | 1 folder |
| Code audit (core vs domain) | Medium | TBD based on answers |

---

## Please Answer Above Questions

Once clarified, I will create the implementation plan.
