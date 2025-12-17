# Feature: Notification Frontend Implementation

## Overview

This feature implements the React Native frontend for the Notification module. It allows users to view a list of in-app notifications, mark them as read, swipe to delete, and manage their notification preferences. It also integrates with the device's push notification system (Expo Notifications) to handle incoming messages using a global store for badge management.

## User Stories

- **As a User**, I want to see a list of my notifications grouped by date, so I can stay updated.
- **As a User**, I want swipe to delete notifications I don't need.
- **As a User**, I want to see a badge count on the bell icon that updates globally.
- **As a User**, I want to click a notification to navigate to the relevant screen (Deep Linking).
- **As a User**, I want to manage my notification preferences (Push channels).

## Acceptance Criteria

### Notification List

- [x] Display list of notifications grouped by "Today", "Yesterday", "Earlier".
- [x] Visual indicator for "unread" state.
- [x] Infinite scroll.
- [x] "Mark All as Read" button.
- [x] **Swipe-to-delete** interaction.

### Global State (Badge)

- [x] **Global Store**: `useNotificationStore` using Zustand.
- [x] Sync unread count on App Focus / Refresh.
- [x] `HeaderBell` consumes this store to show badge.

### Interactions

- [x] Tapping a notification navigates to the target (Deep Link).
  - `quest` -> `/quests/[id]`
  - `social` -> `/social/post/[id]`
- [x] Tapping marks as read.

### Push Notifications

- [x] Register device (Expo Token) on **Session Start** (Login/App Open).
- [x] Request permission only when user opens the Notification screen (Passive).

### Settings

- [x] Screen to toggle Email, Push, and In-App channels.

## Affected Modules

- `client/domain/notification`: Main implementation.
- `client/app/(tabs)/_layout.tsx`: Header Bell integration.

## Data Requirements

- **Notification**: ID, Title, Body, Type, TargetID, TargetType, IsRead, CreatedAt.
- **Store State**: `unreadCount`, `notifications[]`.

## API Endpoints (Existing)

- `GET /api/v1/notifications`
- `PATCH /api/v1/notifications/:id/read`
- `DELETE /api/v1/notifications/:id` (Delete)
- `POST /api/v1/notifications/devices`
- `GET /api/v1/notifications/preferences`

## Multi-Tenancy Considerations

- `TenantID` handled by backend.

## Edge Cases

- **Permission Denied**: Handle gracefully.
- **Offline**: Cache notifications.
