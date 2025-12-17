---
description: Rules for generating UI components in the correct locations
---

# Component Generation Workflow

## When to Use

When creating new UI components for the React Native frontend.

## Base Primitives (`core/ui/`)

Reusable building blocks used across multiple features.

```typescript
import { Button, Card, Text } from '@/core/ui';
```

**Location**: `client/core/ui/ComponentName.tsx`

## Feature Components (`domain/{feature}/components/`)

Feature-specific UI components.

```typescript
import { QuestCard } from '@/domain/quest/components';
```

**Location**: `client/domain/{feature}/components/ComponentName.tsx`

## Rules

| Rule | Description |
|------|-------------|
| **Filename** | PascalCase.tsx |
| **Structure** | Flat only (no nested folders) |
| **Types** | Separate file in `domain/{feature}/types/` |
| **Exports** | Wildcard `export * from './ComponentName'` |
| **Promotion** | 2+ features → move to `core/ui/` |
| **Styling** | NativeWind only (no StyleSheet.create) |

## Example

```typescript
// 1. Create component
// domain/quest/components/QuestCard.tsx
import { Card, CardContent, Text } from '@/core/ui';
import type { QuestCardProps } from '../types/questCard.types';

export function QuestCard({ quest }: QuestCardProps) {
  return (
    <Card>
      <CardContent>
        <Text>{quest.title}</Text>
      </CardContent>
    </Card>
  );
}

// 2. Create types
// domain/quest/types/questCard.types.ts
import type { Quest } from './quest';

export interface QuestCardProps {
  quest: Quest;
}

// 3. Add to barrel export
// domain/quest/components/index.ts
export * from './QuestCard';
```

## Checklist

- [ ] Component uses base primitives from `@/core/ui`
- [ ] Props type in `domain/{feature}/types/`
- [ ] Exported from `components/index.ts`
- [ ] Uses NativeWind (no StyleSheet)
- [ ] PascalCase filename
