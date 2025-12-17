# Feature: Quest Frontend

## Overview

Build the complete Quest module frontend for React Native (Expo), enabling users to **discover, enroll in, and complete quests** while receiving gamification feedback (XP, badges, toasts). This is the "Central Nervous System" of Quester per the Constitution.

**Scope includes backend additions for feedback loop and quiz grading.**

---

## Decisions (Clarified)

| # | Question | Decision |
|---|----------|----------|
| 1 | Quest Event Subscriptions | ✅ Add backend handlers for `quest.step.completed` + `quest.completed` |
| 2 | Quest Enrollment Event | ✅ Add `EventQuestEnrolled` + Toast "🎯 Quest started!" |
| 3 | Step Content Rendering | ✅ Inline player/viewer in modal |
| 4 | Quiz Steps | ✅ Add backend grading endpoint |
| 5 | Search & Sort | ✅ Add search by title + sort (newest, difficulty, XP, popularity) |
| 6 | Navigation Pattern | ✅ Both tabs: "Quests" + "My Quests" |
| 7 | WebSocket for Toasts | ✅ Connect to WebSocket for real-time delivery |
| 8 | Offline Support | ✅ Cache progress for offline viewing |

---

## User Stories

### Player Journey

- As a **player**, I want to browse available quests so that I can find challenges that interest me
- As a **player**, I want to search and sort quests to find what I'm looking for quickly
- As a **player**, I want to view quest details (steps, rewards, difficulty) before enrolling
- As a **player**, I want to enroll in a quest with one tap and receive a Toast confirmation
- As a **player**, I want to see my enrolled quests organized by status (in progress, completed)
- As a **player**, I want to complete quest steps and see my progress update in real-time
- As a **player**, I want to receive real-time Toast notifications (XP, step complete) via WebSocket
- As a **player**, I want to view video/document content inline without leaving the app
- As a **player**, I want to take quizzes and get immediate graded feedback
- As a **player**, I want to see locked steps in sequential quests to understand what's ahead
- As a **player**, I want to view my progress even when offline

---

## Acceptance Criteria

### Quest Discovery

- [ ] Quest list screen shows published quests with pagination (max 20 per page)
- [ ] Each quest card displays: title, image, type badge, difficulty stars, XP reward, enrollee count
- [ ] Filter quests by type (standard, boss, daily)
- [ ] **Search** by title/description with debounced input
- [ ] **Sort** by: newest, difficulty (asc/desc), XP reward, popularity (enrollee count)
- [ ] Pull-to-refresh functionality
- [ ] Empty state when no quests available
- [ ] Loading skeleton while fetching

### Quest Detail

- [ ] Hero image with title overlay
- [ ] Quest metadata: type, difficulty, XP/Coin rewards, enrollee count, spots left (if limited)
- [ ] Step list showing: title, order number, step type icon, XP reward
- [ ] Sequential quests show locked icon on steps not yet reachable
- [ ] "Enroll" button for unenrolled users
- [ ] Progress bar and "Continue" button for enrolled users
- [ ] "Completed" badge for finished quests

### Enrollment

- [ ] Enroll action triggers backend event + real-time Toast: "🎯 Quest started!"
- [ ] Enrollment error handled gracefully (quest full, already enrolled)
- [ ] Navigate to quest progress screen after enrollment

### Progress & Step Completion

- [ ] Progress screen shows enrollment stats (X/Y steps, percent complete)
- [ ] Step list with completion status (checkmark, in-progress, locked)
- [ ] Tap on unlocked step opens step detail modal
- [ ] **Video steps**: Inline video player in modal (react-native-video or expo-av)
- [ ] **Document steps**: Inline WebView for PDF/content
- [ ] **Action steps**: Description + "Mark Complete" button
- [ ] **Quiz steps**: Render questions from `contentData`, submit answers to backend for grading
- [ ] "Complete Step" button triggers completion API + XP Toast via WebSocket
- [ ] On quest complete: celebration screen with total XP/coins earned

### My Quests Tab

- [ ] Separate bottom tab "My Quests"
- [ ] Filter by status: In Progress, Completed, Abandoned
- [ ] Quick-access to continue quest
- [ ] Show progress percentage on each card

### Real-time Feedback (WebSocket)

- [ ] Frontend connects to WebSocket hub on app launch (after auth)
- [ ] Receive Toast payloads for: `quest.enrolled`, `quest.step.completed`, `quest.completed`, `xp.gained`
- [ ] Display Toast UI with icon, title, body, and auto-dismiss

### Offline Support

- [ ] Cache quest list and details locally (AsyncStorage or MMKV)
- [ ] Cache user's enrollments and progress
- [ ] Show cached data when offline with "Offline" indicator
- [ ] Sync changes when back online (optimistic updates with reconciliation)

---

## Affected Modules

### Backend (`server/`) - NEW ADDITIONS

| Path | Description |
|------|-------------|
| `shared/events/events.go` | **[MODIFY]** Add `EventQuestEnrolled` constant |
| `notification/subscribers/subscribers.go` | **[MODIFY]** Add handlers for Quest events |
| `quest/services/progress_service.go` | **[MODIFY]** Publish events on step/quest complete |
| `quest/services/enrollment_service.go` | **[MODIFY]** Publish event on enrollment |
| `quest/services/quiz_service.go` | **[NEW]** Quiz grading logic |
| `quest/controllers/quiz_controller.go` | **[NEW]** Quiz submission endpoint |
| `quest/routes/routes.go` | **[MODIFY]** Add quiz grading route |

### Frontend (`client/`)

| Path | Description |
|------|-------------|
| `domain/quest/types/quest.ts` | Update types to match backend DTOs + quiz types |
| `domain/quest/services/questService.ts` | **[NEW]** API service for quest operations |
| `domain/quest/screens/QuestListScreen.tsx` | **[NEW]** Browse available quests with search/sort |
| `domain/quest/screens/QuestDetailScreen.tsx` | **[NEW]** View quest info + enroll |
| `domain/quest/screens/QuestProgressScreen.tsx` | **[NEW]** Track progress on enrolled quest |
| `domain/quest/screens/MyQuestsScreen.tsx` | **[NEW]** User's enrolled quests |
| `domain/quest/components/QuestCard.tsx` | **[NEW]** Quest list item component |
| `domain/quest/components/StepListItem.tsx` | **[NEW]** Step display with status |
| `domain/quest/components/StepModal.tsx` | **[NEW]** Step content + completion |
| `domain/quest/components/VideoPlayer.tsx` | **[NEW]** Inline video player |
| `domain/quest/components/DocumentViewer.tsx` | **[NEW]** WebView for documents |
| `domain/quest/components/QuizView.tsx` | **[NEW]** Quiz question renderer |
| `domain/quest/components/QuestCompleteCelebration.tsx` | **[NEW]** Reward animation overlay |
| `domain/quest/stores/useQuestStore.ts` | **[NEW]** Zustand store with offline persistence |
| `core/websocket/useWebSocket.ts` | **[NEW]** WebSocket hook for real-time connection |
| `core/websocket/ToastProvider.tsx` | **[NEW]** Global Toast provider for WebSocket messages |
| `core/storage/offlineCache.ts` | **[NEW]** Offline caching utilities |
| `core/ui/ProgressBar.tsx` | **[NEW]** Reusable progress indicator |
| `core/ui/Badge.tsx` | **[NEW]** Type/status badge component |
| `core/ui/Skeleton.tsx` | **[NEW]** Loading placeholder |
| `core/ui/SearchBar.tsx` | **[NEW]** Debounced search input |
| `app/(app)/quests/index.tsx` | **[NEW]** Quest list route |
| `app/(app)/quests/[id].tsx` | **[NEW]** Quest detail route |
| `app/(app)/(tabs)/quests.tsx` | **[NEW]** Quests tab |
| `app/(app)/(tabs)/my-quests.tsx` | **[NEW]** My Quests tab |
| `app/(app)/(tabs)/_layout.tsx` | **[MODIFY]** Add Quest tabs to bottom navigation |

---

## API Endpoints

### Existing (Consumed)

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/quests` | GET | List published quests (paginated) |
| `/quests/:id` | GET | Get quest details with steps |
| `/quests/:id/enroll` | POST | Enroll in quest |
| `/quests/:id/enroll` | DELETE | Abandon quest |
| `/quests/:questId/progress` | GET | Get progress with step status |
| `/quests/:questId/steps/:stepId/complete` | POST | Mark step as complete |
| `/me/quests` | GET | Get user's enrolled quests |

### New (To Build)

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/quests/:questId/steps/:stepId/quiz` | POST | Submit quiz answers for grading |

**Quiz Request:**

```json
{
  "answers": [
    { "questionId": "q1", "selectedOption": "a" },
    { "questionId": "q2", "selectedOption": "c" }
  ]
}
```

**Quiz Response:**

```json
{
  "passed": true,
  "score": 80,
  "correctAnswers": 4,
  "totalQuestions": 5,
  "xpEarned": 25
}
```

---

## Data Requirements

### Quiz ContentData Schema

```json
{
  "questions": [
    {
      "id": "q1",
      "text": "What is the capital of France?",
      "options": [
        { "id": "a", "text": "London" },
        { "id": "b", "text": "Paris" },
        { "id": "c", "text": "Berlin" }
      ],
      "correctAnswer": "b"
    }
  ],
  "passingScore": 70
}
```

### WebSocket Toast Payload

```typescript
interface ToastPayload {
  type: 'quest_enrolled' | 'step_completed' | 'quest_completed' | 'xp_gained';
  title: string;
  body: string;
  icon: string;
  data?: Record<string, unknown>;
}
```

---

## Multi-Tenancy Considerations

- All API calls include `X-Tenant-ID` header (handled by `apiClient`)
- WebSocket connection includes tenant context in handshake
- Offline cache is scoped by tenant + user ID
- Quiz grading enforces TenantID on all queries

---

## Edge Cases

| Scenario | Handling |
|----------|----------|
| Quest full | Show "Quest Full" disabled button, toast error |
| Already enrolled | Show "Continue" instead of "Enroll" |
| Sequential locked steps | Disable tap, show lock icon, tooltip |
| Network error during enroll | Show retry toast, don't navigate away |
| Step completion fails | Show error toast, keep step incomplete |
| Quest deleted while viewing | Navigate back + toast "Quest no longer available" |
| No quests available | Show empty state illustration |
| Offline + action attempted | Queue for sync, show "Will sync when online" |
| Quiz fails (below passing score) | Show results + "Retry" button |
| WebSocket disconnect | Auto-reconnect with exponential backoff |

---

## Implementation Phases

### Phase 1A - Backend Foundations

1. Add `EventQuestEnrolled` to events.go
2. Add notification subscriber handlers for Quest events
3. Modify enrollment service to publish event
4. Modify progress service to publish events
5. Create quiz service + controller + route

### Phase 1B - Frontend Core

1. Update types to match backend DTOs
2. Create quest service (API calls)
3. Create Zustand store with offline persistence
4. Build UI components (QuestCard, StepListItem, etc.)
5. Build screens (QuestList, QuestDetail, QuestProgress, MyQuests)

### Phase 1C - WebSocket & Real-time

1. Create WebSocket hook with auto-reconnect
2. Create ToastProvider for global Toast display
3. Wire up real-time feedback loop

### Phase 1D - Offline & Polish

1. Implement offline caching layer
2. Add optimistic updates
3. Add animations and final polish

---

## Dependencies

- **Existing**: `apiClient`, `useToast`, `useAuth`, NativeWind, Expo Router
- **New Libraries**:
  - `expo-av` - Video playback
  - `react-native-webview` - Document viewing
  - `zustand` - State management (may exist)
  - `@react-native-async-storage/async-storage` or `react-native-mmkv` - Offline storage
  - `react-native-reanimated` - Animations (likely in Expo)
  - `lottie-react-native` - Celebration animations (optional)
