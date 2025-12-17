# Feature: Gamification Dashboard

## Overview

Connect the home dashboard to real gamification backend data (XP, level, badges, leaderboard)
and create dedicated XP history and leaderboard screens.

## Current State

- Home dashboard shows **mock data** (hardcoded XP, stats)
- No API integration with gamification backend
- No XP history or leaderboard screens

## Backend API (Already Built)

| Endpoint | Method | Response |
|----------|--------|----------|
| `/api/v1/me/xp` | GET | XP summary by category |
| `/api/v1/me/xp/history` | GET | XP transaction history |
| `/api/v1/me/level` | GET | Current level, tier, total XP |
| `/api/v1/me/badges` | GET | User's earned badges |
| `/api/v1/me/rank` | GET | User's leaderboard rank |
| `/api/v1/badges` | GET | All available badges |
| `/api/v1/leaderboards/global` | GET | Global leaderboard |
| `/api/v1/leaderboards/weekly` | GET | Weekly leaderboard |

## User Stories

### Dashboard Stats

- As a user, I want to see **real XP** from my activity, not mock data
- As a user, I want to see my **current level** and **tier**
- As a user, I want to see **progress to next level**

### Badges

- As a user, I want to see **how many badges** I've earned
- As a user, I want to **tap to view my badges**

### Leaderboard

- As a user, I want to see my **current rank**
- As a user, I want to access the **full leaderboard**

## Acceptance Criteria

### Home Dashboard Integration

- [ ] XP bar shows real total XP and level
- [ ] Stats show: Quests completed, Badges earned, Current streak
- [ ] Quick stat tapping navigates to detail views

### Gamification Service

- [ ] Create `gamificationService.ts` with API methods
- [ ] Handle loading and error states
- [ ] Cache results with React Query or SWR

### XP History Screen (New)

- [ ] List of XP transactions with source, amount, date
- [ ] Filter by category
- [ ] Pagination

### Leaderboard Screen (New)

- [ ] Top 100 users with rank, name, XP
- [ ] Highlight current user
- [ ] Weekly/Monthly tabs

## Files to Create/Modify

### New Files

| File | Purpose |
|------|---------|
| `domain/gamification/services/gamificationService.ts` | API client |
| `domain/gamification/types/gamification.ts` | TypeScript types |
| `domain/gamification/hooks/useGamification.ts` | Data fetching hook |
| `app/(tabs)/leaderboard.tsx` | Leaderboard screen |
| `app/(tabs)/profile/xp-history.tsx` | XP history screen |
| `app/(tabs)/profile/badges.tsx` | User badges screen |

### Modified Files

| File | Changes |
|------|---------|
| `app/(tabs)/index.tsx` | Connect to real API |
| `app/(tabs)/profile/index.tsx` | Add XP/badges links |

## API Types

```typescript
interface XPSummary {
  total: number;
  byCategory: Record<string, number>;
}

interface UserLevel {
  currentLevel: number;
  tier: 'bronze' | 'silver' | 'gold' | 'platinum' | 'diamond';
  totalXP: number;
  xpToNextLevel: number;
}

interface UserBadge {
  id: string;
  name: string;
  description: string;
  icon: string;
  earnedAt: string;
}

interface LeaderboardEntry {
  rank: number;
  userId: string;
  displayName: string;
  avatarUrl?: string;
  totalXP: number;
  level: number;
}
```

## Verification Plan

- [ ] Dashboard shows real XP from logged-in user
- [ ] Level progress bar calculates correctly
- [ ] Leaderboard loads and displays rankings
- [ ] XP history shows transactions
- [ ] Error states handled gracefully
