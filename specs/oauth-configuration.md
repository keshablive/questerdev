# Feature: OAuth Configuration

## Overview

Complete Google and Apple OAuth integration for the Quester mobile app.

## Current State

- ✅ **Backend endpoints ready**: `/auth/google`, `/auth/apple`
- ✅ **Auth service methods**: `googleLogin()`, `appleLogin()` implemented
- ✅ **OAuth buttons UI**: OAuthButtons component with styling
- ❌ **SDK integration**: Placeholder handlers that show "requires configuration" toast

## Required Setup

### Google Sign-In

1. **Google Cloud Console** (Manual Step)
   - Create OAuth consent screen
   - Create OAuth 2.0 Client IDs:
     - Web application (for token exchange)
     - Android (with SHA-1 fingerprint)
     - iOS (with bundle ID)

2. **Environment Variables**

   ```
   EXPO_PUBLIC_GOOGLE_CLIENT_ID_WEB=xxx.apps.googleusercontent.com
   EXPO_PUBLIC_GOOGLE_CLIENT_ID_IOS=xxx.apps.googleusercontent.com
   ```

3. **Library**: `@react-native-google-signin/google-signin`

### Apple Sign-In

1. **Apple Developer Account** (Manual Step)
   - Enable "Sign in with Apple" capability
   - Configure in App Store Connect

2. **Library**: `expo-apple-authentication`

## User Stories

- As a user, I want to tap "Continue with Google" and authenticate
- As a user, I want to tap "Continue with Apple" and authenticate
- As a user, I want OAuth to pre-fill my name/email

## Acceptance Criteria

- [ ] Google Sign-In works on Android
- [ ] Google Sign-In works on iOS
- [ ] Apple Sign-In works on iOS
- [ ] Proper error handling and loading states
- [ ] Environment variables configured

## Files to Modify

| File | Changes |
|------|---------|
| `LoginScreen.tsx` | Integrate Google/Apple SDKs |
| `RegisterScreen.tsx` | Integrate Google/Apple SDKs |
| `app.json` | Add iOS bundle/scheme config |
| `.env` | Add OAuth client IDs |

## Dependency

> [!IMPORTANT]
> This feature requires **developer account setup** (Google Cloud + Apple Developer).
> Without valid credentials, OAuth cannot be tested.

## Next Steps

1. User provides Google Client IDs
2. User provides iOS bundle identifier
3. Implement SDK integration
4. Test on real device (OAuth doesn't work in Expo Go)
