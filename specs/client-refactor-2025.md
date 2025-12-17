# Feature: Client Architecture Refactor & Optimization

## Overview

The client codebase requires structural organization to decouple `core` from `domain` logic, promote reusable components, and align the router structure with the modular architecture. This ensures scalability, cleaner dependency graphs, and simplified maintenance.

## User Stories

- As a **developer**, I want `core` to be free of domain logic so that I can reuse it without circular dependencies.
- As a **developer**, I want generic UI components (like VideoPlayer) in `core/ui` so that multiple domains can use them.
- As a **developer**, I want the `app` directory to reflect the domain modules so that routing is intuitive.

## Acceptance Criteria

- [ ] **Core Independence**: `client/core` MUST NOT import from `client/domain`.
  - Fix: Move `HeaderBell.tsx` logic to `domain/notification` or make it pure UI.
- [ ] **Component Promotion**: Generic components in domains MUST be moved to `core/ui`.
  - Move `VideoPlayer.tsx` (from Quest).
  - Move `DocumentViewer.tsx` (from Quest, if generic).
- [ ] **App Organization**:
  - `app/messaging` should be integrated into the main navigation structure (e.g., `(tabs)/messages` or `(stack)/messaging`) if it represents a core feature.
  - Review and clean up `app/(tabs)` folder names to match modules (e.g., `market` -> `marketplace`, `learn` -> `lms`).
- [ ] **Barrel Files**: Ensure `index.ts` files in domains are up to date.

## Affected Modules

- **`core/ui`**: Receive generic components, lose domain-coupled components.
- **`domain/quest`**: Lose generic components.
- **`domain/notification`**: Gain `NotificationBell` logic.
- **`app`**: Directory renaming and moving.

## Data Requirements

None. Structural change only.

## API Endpoints

None.

## Multi-Tenancy Considerations

- Refactoring must preserve `TenantID` propagation in any service calls moved.

## Edge Cases

- **Deep Imports**: Update all imports referencing moved files.
- **NativeWind**: Ensure moved components still have access to `global.css` (they will).

- **Messaging Location**: `(tabs)/messaging` (Core Tab).
- **Decoupling Strategy**: Event Bus for Core-Domain communication (e.g., `HeaderBell` listens to `NOTIFICATION_UPDATE`).
- **Naming Convention**: Strict Module Names (e.g., `(tabs)/lms`, `(tabs)/marketplace`).
- **Component Scope**: Aggressive. Promote ANY reusable component to `core/ui`.

## Architecture Decisions (Clarified)

1. **Messaging**: Dedicated tab in the bottom navigation.
2. **Notification Sync**: `HeaderBell` uses an Event Bus, removing direct import of `notificationService`.
3. **Routing**: `app/(tabs)` folders renamed to match `internal/modules` (lms, gamification, etc.).
5. **Event Bus**: Custom lightweight class (`core/utils/EventBus.ts`).
6. **Legacy Routes**: Delete old route files (Clean Break).
7. **Styling**: Pragmatic approach (Convert obvious styles, no strict enforcement).
8. **Testing**: Smoke tests (Build & Run).
