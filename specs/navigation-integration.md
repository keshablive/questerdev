# Feature: Navigation Integration

## Overview

Implement a comprehensive navigation system for the Quester mobile app with bottom tabs for main sections, proper home dashboard, and seamless routing between all 9 domain modules.

## Current State

- Stack-based navigation only (`expo-router`)
- No bottom tabs for main navigation
- Basic placeholder home screen
- 6 app routes: Home, Quests, My Quests, Quest Detail, Quest Progress
- 6 auth routes: Welcome, Login, Register, Forgot/Reset Password

## User Stories

### Primary Navigation

- As a user, I want **bottom tabs** so I can quickly navigate between main sections
- As a user, I want a **Home dashboard** showing my progress, recent activity, and quick actions
- As a user, I want a **Profile tab** to view and manage my account

### Tab Structure

- As a user, I want to see **5 tabs**: Home, Quests, Learn, Social, Profile
- As a user, I want **badge indicators** on tabs for unread notifications
- As a user, I want the **active tab** to be visually distinct

### Deep Linking

- As a user, I want to open quests directly from notifications
- As a user, I want to share quest links with others

## Acceptance Criteria

### Bottom Tab Navigator

- [ ] 5 tabs: Home, Quests, Learn, Social, Profile
- [ ] Icons: Ionicons with filled (active) / outline (inactive) states
- [ ] Labels visible below icons
- [ ] Primary color for active tab
- [ ] **Notification bell icon in header** (top-right, persistent on all tabs)
- [ ] Badge count on bell icon for unread notifications

### Home Dashboard (Full Implementation)

- [ ] Welcome message with user's first name
- [ ] XP progress bar (current level, XP to next)
- [ ] Quick stats: Quests completed, Badges earned, Current streak
- [ ] "Continue Quest" card for active enrollments
- [ ] Recent activity feed (last 5 items)
- [ ] Quick action buttons (Browse Quests, View Leaderboard)

### Placeholder Tabs (Learn & Social)

- [ ] "Coming Soon" message with icon
- [ ] Brief teaser about upcoming features
- [ ] Consistent styling with rest of app

### Profile Tab

- [ ] User avatar with edit option
- [ ] Display name and email
- [ ] Settings: Edit Profile, Notifications, Privacy
- [ ] Biometric toggle (if available)
- [ ] Logout button
- [ ] App version display

### Navigation Flow

- [ ] Tabs persist across screens within each tab
- [ ] Stack navigation for detail screens (Quest Detail, Lesson, etc.)
- [ ] Modal presentation for quick actions (Create Post, etc.)
- [ ] Back button returns to previous screen or tab

## Affected Modules

### Frontend Only (No Backend Changes)

| Module | Changes |
|--------|---------|
| `app/` | New tab layout, restructure routes |
| `core/ui/` | TabBar, TabIcon, StatCard components |
| `domain/gamification/` | XP progress components |
| `core/hooks/` | useTabBadges hook |

## Data Requirements

No new backend entities. Uses existing:

- User profile from `useAuth`
- XP/Level from Gamification API
- Enrollments from Quest API
- Activity feed from Notification API

## Route Structure

```text
app/
├── _layout.tsx              # Root (auth check, session modal)
├── (auth)/                  # Auth routes (unchanged)
│   └── ...
└── (tabs)/                  # Tab navigator
    ├── _layout.tsx          # Tab bar + header with notification bell
    ├── index.tsx            # Home Dashboard
    ├── quests/              # Quests tab (with segment tabs)
    │   ├── _layout.tsx      # Segment tabs: Browse | My Quests
    │   ├── index.tsx        # Quest list (Browse)
    │   ├── my-quests.tsx    # My enrollments
    │   └── [id]/
    │       ├── index.tsx    # Quest detail
    │       └── progress.tsx # Quest progress
    ├── learn/               # LMS tab (placeholder)
    │   └── index.tsx        # "Coming Soon" screen
    ├── social/              # Social tab (placeholder)
    │   └── index.tsx        # "Coming Soon" screen
    └── profile/             # Profile tab
        ├── _layout.tsx
        ├── index.tsx        # Profile overview
        ├── edit.tsx         # Edit profile
        ├── settings.tsx     # Settings
        └── notifications.tsx # Notification settings
```

## API Endpoints Used

| Endpoint | Purpose |
|----------|---------|
| `GET /auth/me` | User profile data |
| `GET /gamification/users/:id/me` | XP, level, stats |
| `GET /quest/enrollments/me` | Active quest enrollments |
| `GET /notifications/recent` | Activity feed (optional) |

## Multi-Tenancy Considerations

- All API calls include `X-Tenant-ID` header (existing)
- No changes needed - navigation is client-only

## UI/UX Requirements

### Tab Bar Design

- Height: 60-70px (iOS safe area aware)
- Background: White with subtle shadow
- Icons: 24px, Ionicons
- Labels: 10px, medium weight
- Active color: Primary blue (#2563EB)
- Inactive: Gray (#6B7280)

### Home Dashboard Cards

- Rounded corners (xl: 16px)
- Subtle shadows
- White background on gray (#f9fafb) surface
- Consistent padding (16px)

## Edge Cases

1. **Empty states**: No quests enrolled, no badges earned
2. **Loading states**: Skeleton loaders for each section
3. **Offline mode**: Show cached data, disable actions that need network
4. **Deep link invalid**: Show error and redirect to Home

## Dependencies

```bash
# Already installed
expo-router (tabs support built-in)
@expo/vector-icons (Ionicons)
```

## Clarified Requirements

| Question | Decision |
|----------|----------|
| Notification bell | Icon in header bar (top-right) |
| Learn/Social tabs | Show "Coming Soon" placeholder |
| Tab order | Home → Quests → Learn → Social → Profile |
| Dashboard scope | Full implementation (XP, stats, activity) |
| My Quests location | Merged into Quests tab (top tabs) |

## Implementation Notes

- Use Expo Router's native tab support (`Tabs` component)
- Rename `(app)` to `(tabs)` for clarity
- Move existing quest routes under `(tabs)/quests/`
- Profile tab is new, needs full screens
