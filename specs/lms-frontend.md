# Feature: LMS Frontend

> **Status**: ✅ Clarified

## Overview

Build the Learn tab with course browsing, lesson viewing, assessments, and certificates.

## Clarified Requirements

| Decision | Answer |
|----------|--------|
| Video Player | `expo-av` |
| Assessment Types | All (MC single, MC multi, T/F, fill blank, short answer) |
| Scope | Full flow (courses → lessons → assessments → certificates) |
| Gamification | Integrate - award XP on completion |
| Toast Triggers | Enrolled, Lesson complete, Assessment passed, Certificate earned |

## Backend API (Ready)

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `GET /courses` | List courses |
| `GET /courses/:id` | Course details |
| `POST /courses/:id/enroll` | Enroll |
| `GET /courses/:id/lessons` | Course lessons |
| `GET /courses/:id/lessons/:id` | Lesson content |
| `POST /lessons/:id/complete` | Mark complete |
| `GET /lessons/:id/assessment` | Get quiz |
| `POST /lessons/:id/assessment/submit` | Submit answers |
| `GET /me/courses` | My enrollments |
| `GET /me/certificates` | My certs |

## Route Structure

```
(tabs)/learn/
├── _layout.tsx           # Stack navigator
├── index.tsx             # Course list (replace ComingSoon)
├── my-courses.tsx        # My enrollments
├── certificates.tsx      # My certificates
└── [courseId]/
    ├── index.tsx         # Course detail
    └── [lessonId]/
        ├── index.tsx     # Lesson viewer (video/text)
        └── assessment.tsx
```

## Files to Create

### Types & Services

- `domain/lms/types/lms.ts`
- `domain/lms/services/lmsService.ts`
- `domain/lms/hooks/useCourses.ts`

### Components

- `components/lms/CourseCard.tsx`
- `components/lms/LessonRow.tsx`
- `components/lms/VideoPlayer.tsx`
- `components/lms/AssessmentQuestion.tsx`
- `components/lms/CertificateCard.tsx`

### Screens

- `app/(tabs)/learn/_layout.tsx`
- `app/(tabs)/learn/index.tsx`
- `app/(tabs)/learn/my-courses.tsx`
- `app/(tabs)/learn/certificates.tsx`
- `app/(tabs)/learn/[courseId]/index.tsx`
- `app/(tabs)/learn/[courseId]/[lessonId]/index.tsx`
- `app/(tabs)/learn/[courseId]/[lessonId]/assessment.tsx`

## Gamification Integration

- Lesson completion → Award XP via gamification service
- Course completion → Award badge (if configured)
- Toast notifications for all achievements

## Acceptance Criteria

- [ ] Course list with search/filter
- [ ] Course detail with lesson list
- [ ] Video player with progress tracking
- [ ] All 5 assessment question types
- [ ] Progress bar showing completion
- [ ] Certificate display
- [ ] XP awarded on lesson complete
- [ ] Toast notifications on all actions
