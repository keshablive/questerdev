# Feature: Client TypeScript Error Resolution

## Overview

Fix all TypeScript errors in the React Native client to achieve clean `npm run typecheck`. This involves addressing NativeWind type declarations, component prop mismatches, and Expo Router strict typing issues.

## Problem Statement

Currently 57 TypeScript errors blocking clean builds:

- **NativeWind className**: Components don't recognize `className` prop
- **Expo Router**: Strict path typing rejects dynamic routes
- **Component Props**: Missing or mismatched prop definitions
- **Missing Imports**: Some type declarations not found

## Affected Areas

| Area | Error Count | Root Cause |
|------|-------------|------------|
| NativeWind | ~40 | Missing type augmentation |
| Expo Router | ~10 | Strict typed routes |
| Messaging | 8 | Prop mismatches |
| Social | 5 | User type conflicts |
| Streaming | 4 | Component props |

## Acceptance Criteria

- [ ] `npm run typecheck` exits with 0 errors
- [ ] No `// @ts-ignore` or `// @ts-expect-error` suppressions
- [ ] All component props properly typed
- [ ] NativeWind className works across all components

## Solutions

### 1. NativeWind Type Augmentation

- Create proper `nativewind-env.d.ts` with module augmentation
- Reference NativeWind v4 types correctly

### 2. Expo Router Typing

- Use `RelativePathString` type for dynamic routes
- Or configure `typed-routes: false` in app.json

### 3. Component Prop Fixes

- Add missing props to interfaces
- Fix prop type mismatches
- Ensure Avatar, Button, Skeleton support `className`

### 4. Import Fixes

- Verify all `@/` path aliases resolve
- Add missing package types

## Multi-Tenancy Considerations

N/A - This is a type-safety fix, no runtime behavior changes.

## Edge Cases

- Ensure fixes don't break NativeWind Babel transformer
- Verify Expo Router navigation still works at runtime

## Decisions (Clarified)

1. **Expo Router**: Generate proper typed routes via `npx expo customize`
2. **NativeWind**: Use module augmentation in `nativewind-env.d.ts`
3. **Component Props**: All components support both `className` AND `style`
4. **Error Tolerance**: Target **zero errors** (strict)
