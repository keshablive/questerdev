# Specification: Documentation Update for Component Generation

## Overview

Update project documentation to reflect the new client directory structure where:

- `core/ui/` contains **base UI primitives** (Button, Card, Input, etc.)
- `domain/[feature]/components/` contains **feature-specific UI components**

This ensures all AI agents and developers generate components in the correct locations.

---

## User Stories

- As a developer, I want clear documentation on where to place new UI components, so that I follow the correct architecture.
- As an AI agent, I want `CONSTITUTION.md` and `DEVELOPMENT.md` to specify the correct component paths, so that generated code follows project conventions.

---

## Acceptance Criteria

- [ ] `CONSTITUTION.md` Project Structure section updated with `core/ui/` instead of `components/ui/`
- [ ] `DEVELOPMENT.md` includes Frontend Component Placement guidelines
- [ ] `rules.md` updated with component generation rules
- [ ] Old specs (`specs/*.md`) with `components/ui/` references cleaned up
- [ ] `memory/CODEBASE_MAP.md` updated with correct structure

---

## Affected Files

| File | Change |
|------|--------|
| `CONSTITUTION.md` | Update Project Structure diagram |
| `DEVELOPMENT.md` | Add Component Placement section |
| `rules.md` | Add component generation rules |
| `memory/CODEBASE_MAP.md` | Update client structure |
| `specs/architecture-nativewind-fixes.md` | Mark as completed or remove |
| `specs/quest-frontend.md` | Update component paths |
| `specs/navigation-integration.md` | Update component paths |

---

## Proposed Changes

### 1. CONSTITUTION.md (Line 151-158)

**Current:**

```
├── client/                      # React Native Frontend
│   ├── app/                     # Expo Router pages
│   ├── core/                    # Shared framework (api, hooks, middleware)
│   ├── domain/                  # 9 Feature Modules
│   └── components/ui/           # Shared UI primitives  ⬅️ OUTDATED
```

**Proposed:**

```
├── client/                      # React Native Frontend
│   ├── app/                     # Expo Router pages
│   ├── core/                    # Shared framework
│   │   ├── ui/                  # Base UI primitives (Button, Card, etc.)
│   │   ├── lib/                 # Utilities (cn, etc.)
│   │   ├── theme/               # Theme configuration
│   │   └── hooks/               # Shared hooks
│   └── domain/                  # 9 Feature Modules
│       └── {feature}/           # Each feature module
│           ├── components/      # Feature-specific UI
│           ├── logic/           # Services & business logic
│           ├── hooks/           # Feature hooks
│           └── types/           # Feature types
```

---

### 2. DEVELOPMENT.md - Add Component Placement Section

Add after Section 3.2:

```markdown
### 3.3 Component Placement Rules

**UI Generation follows a two-layer system:**

| Layer | Path | Purpose | Examples |
|-------|------|---------|----------|
| **Base Primitives** | `core/ui/` | Reusable building blocks | Button, Card, Input, Text |
| **Feature Components** | `domain/{feature}/components/` | Feature-specific UI | QuestCard, UserAvatar, ChatBubble |

**Import Pattern:**

```typescript
// Base primitives - use barrel export
import { Button, Card, Text } from '@/core/ui';

// Feature components - use barrel export from domain
import { QuestCard, QuestProgress } from '@/domain/quest/components';
```

**Generation Rules:**

1. **New base primitives** → Add to `core/ui/` with PascalCase filename
2. **Feature-specific UI** → Add to `domain/{feature}/components/` with PascalCase
3. **Always export** from the feature's `components/index.ts` barrel file
4. **Import base primitives** when building feature components

**Example - Creating a QuestCard:**

```typescript
// domain/quest/components/QuestCard.tsx
import { Card, CardContent, Text, Progress } from '@/core/ui';

export function QuestCard({ quest }: QuestCardProps) {
  return (
    <Card>
      <CardContent>
        <Text>{quest.title}</Text>
        <Progress value={quest.progress} />
      </CardContent>
    </Card>
  );
}
```

```

---

### 3. rules.md - Add Component Generation Rules

Add to the Architecture Reference section:

```markdown
### Component Generation Rules

| New Component Type | Location | Filename |
|--------------------|----------|----------|
| Base UI primitive | `client/core/ui/` | PascalCase.tsx |
| IAM components | `client/domain/iam/components/` | PascalCase.tsx |
| Quest components | `client/domain/quest/components/` | PascalCase.tsx |
| Other feature | `client/domain/{feature}/components/` | PascalCase.tsx |

**All feature components MUST:**
1. Import base primitives from `@/core/ui`
2. Be exported from `domain/{feature}/components/index.ts`
3. Use PascalCase filenames
4. Use NativeWind for styling (no StyleSheet.create)
```

---

## Edge Cases

1. **Shared feature components** - If a component is used by 2+ features, promote to `core/ui/`
2. **Complex feature UI** - Can nest within `domain/{feature}/components/` (e.g., `/quest/QuestWizard/`)
3. **Feature-specific hooks** - Go to `domain/{feature}/hooks/`, not `core/hooks/`

---

## Clarified Decisions

| # | Question | Decision |
|---|----------|----------|
| 1 | Old specs handling | **Update in-place** - Replace old paths in existing specs |
| 2 | Domain module barrels | **Placeholder barrels** - Empty `index.ts` for all 9 modules |
| 3 | Component promotion | **Strict rule** - Components used by 2+ features MUST be promoted to `core/ui/` |
| 4 | CODEBASE_MAP.md | **Auto-generated** - Add script to `package.json` |
| 5 | Rules location | **Workflow file** - Create `.agent/workflows/component-generation.md` |
| 6 | Component nesting | **Flat only** - No nested folders in `domain/{feature}/components/` |
| 7 | Type co-location | **Separate file** - Types go in `domain/{feature}/types/` |
| 8 | Barrel export style | **Wildcard re-exports** - `export * from './ComponentName'` |
| 9 | CODEBASE_MAP scope | **Source only** - Include `client/`, `server/`, `settings/` |

---

## Validation

After implementation:

1. Grep for `components/ui/` in all `.md` files - should return 0 results
2. Verify all 9 domain modules have `components/index.ts` barrel files
3. Run `npm run generate:codebase-map` successfully
4. Workflow file exists at `.agent/workflows/component-generation.md`
