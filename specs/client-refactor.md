# Feature: Client Refactor & Migration

## Overview

Refactor the current `client` directory by migrating business logic from `settings/backups/client-backup-20251215`. The goal is to restore the full application functionality while preserving the recent configuration fixes that resolved web rendering issues (NativeWind v4, Metro config, Babel config).

## Migration Strategy

**Hybrid Approach**:

1. **Preserve**: All configuration files and the root-level setup that is currently working.
2. **Replace**: The core logic directories (`app`, `core`, `domain`, `assets`) will be replaced with versions from the backup.
3. **Patch**: Specific files known to cause web issues (identified in previous sessions) will be patched immediately after migration to ensure the app remains functional.

## Affected Modules

- `client/app` (Router & Screens) - Will be overwritten from backup, then patched.
- `client/core` (Shared Utilities) - Will be overwritten from backup.
- `client/domain` (Business Logic) - Will be overwritten from backup.
- `client/assets` (Images/Fonts) - Will be overwritten from backup.
- `client/components` & `client/constants` - Will be deleted (cleanup).

## Steps

### 1. Cleanup

- Delete `client/components`
- Delete `client/constants`
- Delete `client/app/*` (Clear current app folder to avoid stale files)

### 2. Migration (Copy from Backup)

- Copy `settings/backups/client-backup-20251215/app` -> `client/app`
- Copy `settings/backups/client-backup-20251215/core` -> `client/core`
- Copy `settings/backups/client-backup-20251215/domain` -> `client/domain`
- Copy `settings/backups/client-backup-20251215/assets` -> `client/assets`

### 3. Critical Patches (Re-applying Fixes)

These changes MUST be re-applied to the files copied from backup:

#### A. `client/app/_layout.tsx`

- **Root Redirect**: Add logic to handle root path `/` and redirect to `/(tabs)` or `/(auth)/login`.
- **Web Initialization**: Ensure `isInitialized` defaults to `true` on web to avoid infinite loading.
- **Global CSS**: Ensure `import '../global.css';` is present.

#### B. `client/core/utils/secureStorage.ts`

- **Web Fallback**: Implement `localStorage` fallback for `expo-secure-store` to prevent web crashes.

#### C. `client/domain/quest/utils/offlineCache.ts`

- **Web Fallback**: Implement `localStorage` fallback for `react-native-mmkv` to prevent web crashes.

#### D. Typed Routes

- **Disable**: Verify `typedRoutes` is disabled in `app.json` or cast `href` to `any` where necessary to avoid TypeScript errors during migration.

### 4. Dependencies

- Install missing dependencies found in backup:
  - `@react-native-async-storage/async-storage`
  - `react-native-webview`

## Verification Plan

1. **Typecheck**: Run `tsc --noEmit` to identify any breaking type errors.
2. **Web Rendering**: Start web server and verify:
    - Login Screen loads (no white screen).
    - No infinite loading spinner.
    - Console is free of critical initialization errors.
3. **Basic Navigation**: functionality test (Login -> Home).
