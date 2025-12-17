# Feature: IAM Auth Screens Enhancement

> **Status**: Clarified ✅  
> **Version**: 1.1  
> **Date**: 2025-12-14

---

## Overview

Enhance the existing IAM Auth Screens to provide a production-ready authentication experience including protected route handling, session token refresh, OAuth login, biometric authentication, and proper UI/UX polish.

### Current State

| Component | Status | Notes |
|-----------|--------|-------|
| **Backend Auth API** | ✅ Complete | 7 endpoints (register, login, refresh, logout, me, forgot-password, reset-password) |
| **AuthService** | ✅ Complete | API client with all methods |
| **useAuth Hook** | ✅ Complete | Zustand store with persist |
| **LoginScreen** | ✅ Complete | Form validation, error handling |
| **RegisterScreen** | ✅ Complete | All fields, terms checkbox |
| **ForgotPasswordScreen** | 🟡 Partial | Basic implementation |
| **ResetPasswordScreen** | 🟡 Partial | Basic implementation |
| **WelcomeScreen** | 🟡 Basic | Landing page only |
| **Protected Routes** | ❌ Missing | Need auth guard |
| **Token Refresh** | ❌ Missing | Auto-refresh mechanism |
| **Biometric Auth** | ❌ Missing | Face ID / Fingerprint |
| **OAuth** | ❌ Missing | Google / Apple login |
| **Session Persistence** | 🟡 Partial | Uses AsyncStorage, should use SecureStore |

---

## Clarified Requirements

| Question | Decision | Rationale |
|----------|----------|-----------|
| **Tenant Selection** | Hardcoded in config | Single-tenant deployment per app build |
| **OAuth** | Include in Phase 1 | Google + Apple OAuth for faster onboarding |
| **Biometric** | Include in Phase 1 | Face ID / Fingerprint for quick re-login |
| **Session Expiry** | Modal with re-login | Show "session expired" modal, not silent redirect |
| **Password Policy** | Strong (8+ upper/num/symbol) | 8+ chars + 1 uppercase + 1 number + 1 symbol |
| **Welcome Screen** | Onboarding carousel | 3-4 slides showcasing app features |
| **Terms & Conditions** | Mandatory checkbox | Required acceptance before registration |

---

## User Stories

1. **As a new user**, I want to register with email/password so that I can access the platform.
2. **As a returning user**, I want to login quickly so that I can continue where I left off.
3. **As a user who forgot password**, I want to reset it via email so that I can regain access.
4. **As a mobile user**, I want to use Face ID / Fingerprint so that login is faster.
5. **As a user**, I want my session to persist securely so that I stay logged in.
6. **As a developer**, I want protected routes to auto-redirect unauthenticated users.
7. **As a new user**, I want to sign up with Google/Apple so that registration is faster.
8. **As a first-time user**, I want to see what the app offers before signing up.

---

## Acceptance Criteria

### Phase 1: Core + OAuth + Biometric

- [ ] **AC1**: Protected route wrapper redirects unauthenticated users to login
- [ ] **AC2**: Auth tokens stored in SecureStore (not AsyncStorage)
- [ ] **AC3**: Token auto-refresh 5 minutes before expiry
- [ ] **AC4**: Logout clears all stored credentials
- [ ] **AC5**: Loading state shows spinner during auth operations
- [ ] **AC6**: Error messages are user-friendly (no internal codes)
- [ ] **AC7**: Google OAuth login works on iOS and Android
- [ ] **AC8**: Apple Sign-In works on iOS (required by App Store)
- [ ] **AC9**: Biometric prompt after first successful login
- [ ] **AC10**: Quick re-login with Face ID / Fingerprint
- [ ] **AC11**: Session expired shows modal with re-login button

### Phase 2: UX Polish

- [ ] **AC12**: Welcome screen with 3-4 slide onboarding carousel
- [ ] **AC13**: Form validation shows inline errors in real-time
- [ ] **AC14**: Password strength indicator on register (must meet policy)
- [ ] **AC15**: "Remember me" persists email for quick login
- [ ] **AC16**: Toast notifications on auth success/failure
- [ ] **AC17**: Terms checkbox is mandatory before register

### Password Policy

```
Minimum 8 characters
At least 1 uppercase letter (A-Z)
At least 1 number (0-9)
At least 1 special character (!@#$%^&*...)
```

---

## Affected Modules

### Frontend

| Path | Action | Description |
|------|--------|-------------|
| `core/hooks/useAuth.ts` | MODIFY | SecureStore, token refresh, OAuth |
| `core/hooks/useProtectedRoute.ts` | NEW | Auth guard hook |
| `core/utils/secureStorage.ts` | NEW | SecureStore wrapper |
| `domain/iam/components/PasswordStrength.tsx` | NEW | Password strength indicator |
| `domain/iam/components/BiometricPrompt.tsx` | NEW | Biometric auth UI |
| `domain/iam/components/SessionExpiredModal.tsx` | NEW | Re-login modal |
| `domain/iam/components/OnboardingCarousel.tsx` | NEW | Welcome slides |
| `domain/iam/components/OAuthButtons.tsx` | NEW | Google/Apple buttons |
| `domain/iam/screens/WelcomeScreen.tsx` | MODIFY | Add onboarding carousel |
| `domain/iam/screens/LoginScreen.tsx` | MODIFY | Add OAuth, biometric |
| `domain/iam/screens/RegisterScreen.tsx` | MODIFY | Add password strength, OAuth |
| `app/(app)/_layout.tsx` | MODIFY | Add auth guard |
| `app/_layout.tsx` | MODIFY | Root auth check |

### Backend (Minor)

| Path | Action | Description |
|------|--------|-------------|
| `iam/controllers/auth_controller.go` | MODIFY | Add Google/Apple OAuth endpoints |
| `iam/services/auth_service.go` | MODIFY | Add OAuth verification logic |

---

## Data Requirements

### SecureStore Keys

| Key | Data | Encryption |
|-----|------|------------|
| `auth_token` | JWT access token | AES-256 |
| `refresh_token` | Refresh token | AES-256 |
| `biometric_enabled` | boolean flag | Plain |
| `remembered_email` | Last used email | Plain |

### Tenant Configuration

```typescript
// app.config.ts or env
export const TENANT_ID = process.env.EXPO_PUBLIC_TENANT_ID;
// Set at build time, one tenant per app deployment
```

---

## API Endpoints

### Existing

| Method | Endpoint | Purpose |
|--------|----------|---------|
| POST | `/auth/register` | Create account |
| POST | `/auth/login` | Authenticate |
| POST | `/auth/refresh` | Get new access token |
| POST | `/auth/logout` | Invalidate session |
| GET | `/auth/me` | Get current user |
| POST | `/auth/forgot-password` | Request reset email |
| POST | `/auth/reset-password` | Reset with token |

### New (OAuth)

| Method | Endpoint | Purpose |
|--------|----------|---------|
| POST | `/auth/google` | Login with Google ID token |
| POST | `/auth/apple` | Login with Apple identity token |

---

## Multi-Tenancy Considerations

- ✅ Tenant ID is hardcoded in app build config
- ✅ All auth endpoints require `X-Tenant-ID` header
- ✅ User is scoped to tenant
- ✅ Sessions are tenant-isolated
- ✅ OAuth users are created within the configured tenant

---

## Edge Cases

1. **Token expires during API call** → Auto-refresh and retry
2. **Refresh token expired** → Show session expired modal with re-login
3. **Biometric not enrolled** → Skip biometric, use password only
4. **Biometric fails 3 times** → Fallback to password
5. **Network offline during login** → Show offline message
6. **Invalid reset token** → Show "token expired" message
7. **Email already registered** → Show specific error
8. **OAuth account exists with password** → Link accounts or show error
9. **Password doesn't meet policy** → Show strength indicator, block submit
10. **Terms not accepted** → Disable register button

---

## Feedback Loop (Toast Notifications)

| Event | Toast Type | Message |
|-------|------------|---------|
| Login success | success | "Welcome back, {firstName}!" |
| Login failure | error | "Invalid email or password" |
| Register success | success | "Account created! Welcome to Quester" |
| OAuth success | success | "Signed in with {provider}" |
| Logout | info | "You've been logged out" |
| Password reset sent | success | "Check your email for reset link" |
| Password reset done | success | "Password updated successfully" |
| Session expired | warning | "Session expired. Please login again" |
| Biometric enabled | success | "Quick login enabled!" |

---

## Dependencies

```json
{
  "expo-secure-store": "~14.0.0",
  "expo-local-authentication": "~15.0.0",
  "expo-auth-session": "~6.0.0",
  "expo-apple-authentication": "~7.0.0",
  "@react-native-google-signin/google-signin": "^13.0.0"
}
```

---

## Onboarding Carousel Content

| Slide | Title | Description | Icon |
|-------|-------|-------------|------|
| 1 | Welcome to Quester | Your gamified learning journey starts here | 🎮 |
| 2 | Complete Quests | Learn by doing - complete tasks and earn XP | 🏆 |
| 3 | Unlock Badges | Show off your achievements | 🎖️ |
| 4 | Join the Community | Connect with fellow learners | 👥 |

---

## Verification Plan

### Automated Tests

```bash
cd client && npm test -- --testPathPattern=iam
```

- [ ] useAuth store actions (login, register, logout, refresh)
- [ ] AuthService API calls
- [ ] Form validation logic
- [ ] Password policy validation
- [ ] SecureStore operations

### Manual Verification

1. **Onboarding**: First app open → See 4-slide carousel → Swipe through → Get Started
2. **Register**: Fill form → Terms checkbox → Password strength → Submit → Success toast
3. **Login**: Email/password → Login → Welcome toast → Biometric prompt → Enable
4. **OAuth**: Tap Google → Authenticate → Success toast → Biometric prompt
5. **Biometric**: Reopen app → Face ID prompt → Quick login
6. **Protected Route**: Open /quests without login → Redirects to /login
7. **Session Expiry**: Wait for token expiry → Modal appears → Re-login works
8. **Password Reset**: Forgot password → Email link → New password → Success

---

## Implementation Order

1. Backend: OAuth endpoints (Google/Apple verification)
2. `secureStorage.ts` - SecureStore wrapper
3. `useAuth.ts` - Migrate to SecureStore, add refresh logic
4. `useProtectedRoute.ts` - Auth guard hook
5. `SessionExpiredModal.tsx` - Re-login modal
6. `PasswordStrength.tsx` - Password policy indicator
7. `OAuthButtons.tsx` - Google/Apple buttons
8. `OnboardingCarousel.tsx` - Welcome slides
9. Update screens - Login, Register, Welcome
10. `BiometricPrompt.tsx` - Face ID / Fingerprint
11. `_layout.tsx` updates - Root auth check + guard
