# Architecture Snapshot

> **Last Updated**: 2025-12-11  
> **Version**: 1.0.0

---

## System Overview

**Quester** is an enterprise-grade, multi-tenant gamified learning and community platform.

```
┌─────────────────────────────────────────────────────────────┐
│                    📱 React Native Client                    │
│                  (Expo 54, NativeWind v4)                   │
└─────────────────────────┬───────────────────────────────────┘
                          │ HTTPS/WSS
┌─────────────────────────▼───────────────────────────────────┐
│                    🖥️ Go Backend (Fiber)                     │
│                     Modular Monolith                        │
├─────────────────────────────────────────────────────────────┤
│  ┌─────┐ ┌───────┐ ┌─────────────┐ ┌─────┐ ┌────────┐      │
│  │ IAM │ │ Quest │ │Gamification │ │ LMS │ │ Social │      │
│  └─────┘ └───────┘ └─────────────┘ └─────┘ └────────┘      │
│  ┌───────────┐ ┌─────────────┐ ┌───────────┐ ┌────────────┐│
│  │ Streaming │ │ Marketplace │ │ Messaging │ │Notification││
│  └───────────┘ └─────────────┘ └───────────┘ └────────────┘│
└─────────────────────────┬───────────────────────────────────┘
                          │
┌─────────────────────────▼───────────────────────────────────┐
│                    💾 Data Layer                             │
│         PostgreSQL 18 (PostGIS) + Redis 8                   │
└─────────────────────────────────────────────────────────────┘
```

---

## 9 Domain Modules

| Module | Backend Status | Frontend Status | Key Entities |
|--------|---------------|-----------------|--------------|
| **iam** | ✅ Complete scaffolding | ✅ Types | User, Role, Permission, Session |
| **quest** | ✅ Models | ✅ Types | Quest, Step, Enrollment, Progress |
| **gamification** | ✅ Models | ✅ Types | XP, Level, Badge, Leaderboard |
| **lms** | ✅ Models | ✅ Types | Course, Lesson, Assessment, Certificate |
| **social** | ✅ Models | ✅ Types | Post, Comment, Like, Follow |
| **streaming** | ✅ Models | ✅ Types | Stream, VOD, Recording |
| **marketplace** | ✅ Models | ✅ Types | Product, Order, Listing |
| **messaging** | ✅ Models | ✅ Types | Conversation, Message |
| **notification** | ✅ Models | ✅ Types | Notification, Template |

---

## Critical Mandates

1. **TenantID** - ALL database queries MUST filter by TenantID
2. **No `any`** - TypeScript must use explicit types
3. **Context First** - Go functions receive `context.Context` as first param
4. **Module Isolation** - No cross-module imports
5. **Feedback Loop** - Every state change triggers Toast notification

---

## Tech Stack

| Layer | Technology | Version |
|-------|------------|---------|
| Backend | Go + Fiber | 1.24 / v2 |
| Frontend | React Native + Expo | 0.77 / 54 |
| Database | PostgreSQL + PostGIS | 18+ |
| Cache | Redis | 8+ |
| Styling | NativeWind (Tailwind) | v4 |
| State | Zustand | v5 |
