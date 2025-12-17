# Feature: Client Reinstallation (React Native Reusables)

## Overview

The current React Native client is experiencing web rendering issues. We will backup the current client and perform a fresh installation using `@react-native-reusables/cli`, which provides a pre-configured Expo + NativeWind v4 setup with essential UI blocks.

## Problem Statement

The current client setup has unresolved web rendering and configuration issues.

## User Stories

- As a **developer**, I want a clean, working Expo + NativeWind setup using `@react-native-reusables/cli` for rapid UI development.
- As a **developer**, I want to preserve all existing business logic (`core/` and `domain/`) and wire it to the new UI blocks.
- As a **tester**, I want the app to render correctly on web, iOS, and Android platforms.

## Acceptance Criteria

- [ ] Current `client/` folder backed up to `settings/backups/client-backup-YYYYMMDD/`
- [ ] New Expo project created using `npx @react-native-reusables/cli@latest init`
- [ ] All available "Blocks" (Authentication, etc.) installed via CLI
- [ ] Existing `AuthService` (`core/`) logic integrated into the new Auth blocks
- [ ] `TenantID` header injected in all API calls
- [ ] Basic app renders correctly on web (verified in browser)

## Proposed Actions

### Phase 1: Backup Current Client

1. Create `settings/backups/` directory
2. Copy entire `client/` folder to `settings/backups/client-backup-<timestamp>/`
3. Verify backup integrity

### Phase 2: Fresh Reusables Installation

1. Delete current `client/` contents (except .gitignore if present)
2. Initialize new project:

   ```bash
   npx @react-native-reusables/cli@latest init client
   ```

   (Select `npm` as package manager)

3. Add Authentication Blocks:

   ```bash
   npx @react-native-reusables/cli@latest add auth-screen
   # Or specific components as per CLI capability
   ```

### Phase 3: Migration & Integration

1. Restore `core/` directory (API, Hooks, Util).
2. Restore `domain/` directory.
3. Wire new Auth screens to `useAuth` hook.
4. Ensure `apiClient.ts` injects `X-Tenant-ID`.

## Multi-Tenancy Considerations

- All API calls MUST include `X-Tenant-ID` header.
- This should be handled centrally in the `apiClient` interceptor.

## Risks

| Risk | Mitigation |
|------|------------|
| CLI fails | Fallback to manual setup referencing Reusables docs |
| Logic mismatch | Adapt `useAuth` hook signature if needed |
