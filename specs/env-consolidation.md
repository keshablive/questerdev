# Feature: Centralized Environment Configuration

## Overview

Consolidate all environment variables from client, server, and docker-compose into a unified root `.env` file with synchronized sub-environment files for each component.

## Problem

Currently, environment configuration is fragmented:

- **Client**: `client/.env` with Expo variables
- **Server**: No `.env` file (uses defaults in code)
- **Docker**: `settings/docker/docker-compose.yml` with inline defaults
- **Root**: No centralized configuration

This causes:

1. Configuration drift between environments
2. Difficulty managing secrets
3. Confusion about which variables to set

## User Stories

- As a **developer**, I want a single `.env` file at the project root, so that I can configure all services in one place
- As a **devops engineer**, I want consistent variable naming, so that deployment automation is reliable
- As a **developer**, I want component-specific `.env` files, so that each service reads only its relevant variables

## Acceptance Criteria

- [ ] Root `.env` contains ALL environment variables for client, server, and docker
- [ ] `client/.env` is generated/synced from root `.env` (EXPO_PUBLIC_* variables)
- [ ] `server/.env` is generated/synced from root `.env` (backend variables)
- [ ] Docker-compose reads from root `.env` via `env_file` directive
- [ ] `.env.example` provided with all variables documented
- [ ] Existing defaults preserved for development mode
- [ ] Clear documentation for each variable

## Affected Components

| Component | Changes |
|-----------|---------|
| Project Root | New `.env` and `.env.example` |
| `client/` | Updated `.env` matching root |
| `server/` | New `.env` matching root |
| `settings/docker/` | Updated `docker-compose.yml` |

## Environment Variables Inventory

### Database (Postgres)

| Variable | Default | Used By |
|----------|---------|---------|
| `POSTGRES_USER` | `postgres` | Docker, Server |
| `POSTGRES_PASSWORD` | `password` | Docker, Server |
| `POSTGRES_DB` | `quester` | Docker, Server |
| `POSTGRES_PORT` | `5432` | Docker |
| `DATABASE_URL` | (constructed) | Server |

### Cache (Redis)

| Variable | Default | Used By |
|----------|---------|---------|
| `REDIS_URL` | `redis://localhost:6379` | Server |
| `REDIS_PORT` | `6379` | Docker |

### Server

| Variable | Default | Used By |
|----------|---------|---------|
| `PORT` | `8080` | Server |
| `API_PORT` | `8080` | Docker |
| `ENVIRONMENT` | `development` | Server, Docker |
| `LOG_LEVEL` | `info` | Server |
| `FRONTEND_URL` | `http://localhost:3000` | Server |
| `DEFAULT_TENANT_ID` | `00000000-0000-0000-0000-000000000001` | Server, Client |

### Authentication

| Variable | Default | Used By |
|----------|---------|---------|
| `JWT_SECRET` | `development-secret-key-min-32-chars!!` | Server |
| `JWT_EXPIRY` | `24h` | Server |
| `JWT_REFRESH_EXPIRY` | `168h` | Server |

### OAuth

| Variable | Default | Used By |
|----------|---------|---------|
| `GOOGLE_CLIENT_ID` | (empty) | Server |
| `APPLE_CLIENT_ID` | (empty) | Server |
| `APPLE_TEAM_ID` | (empty) | Server |
| `APPLE_KEY_ID` | (empty) | Server |

### Email (Resend)

| Variable | Default | Used By |
|----------|---------|---------|
| `RESEND_API_KEY` | (empty) | Server |
| `RESEND_FROM_ADDRESS` | `noreply@quester.app` | Server |
| `RESEND_FROM_NAME` | `Quester` | Server |

### Streaming

| Variable | Default | Used By |
|----------|---------|---------|
| `RTMP_SERVER_URL` | (empty) | Server |

### Client (Expo)

| Variable | Default | Used By |
|----------|---------|---------|
| `EXPO_PUBLIC_API_URL` | `http://localhost:8080/api/v1` | Client |
| `EXPO_PUBLIC_TENANT_ID` | `00000000-0000-0000-0000-000000000001` | Client |
| `EXPO_PUBLIC_DEV_BYPASS_AUTH` | `true` | Client |

### Monitoring

| Variable | Default | Used By |
|----------|---------|---------|
| `GF_SECURITY_ADMIN_PASSWORD` | `admin` | Grafana |
| `GF_USERS_ALLOW_SIGN_UP` | `false` | Grafana |

## Proposed File Structure

```
quester/
├── .env                    # Master config (all variables)
├── .env.example            # Template with descriptions
├── client/
│   └── .env                # Client-specific (synced from root)
├── server/
│   └── .env                # Server-specific (synced from root)
└── settings/docker/
    └── docker-compose.yml  # Uses env_file: ../../.env
```

## Synchronization Strategy

### ✅ Decision: Generated Files (Option B)

- Root `.env` is the **single source of truth**
- Script auto-generates `client/.env` and `server/.env` from root
- Command: `npm run env:sync` or `make env`
- CI/CD validates generated files match source

### Script Behavior

```bash
# Generate component .env files from root
./scripts/sync-env.sh

# Or via npm
npm run env:sync
```

The script will:

1. Read root `.env`
2. Extract `EXPO_PUBLIC_*` variables → `client/.env`
3. Extract server variables → `server/.env`
4. Warn if root `.env` is missing required variables

---

## Docker-Compose Integration

### ✅ Decision: Hybrid (Option C)

- Use `env_file` directive to load from root `.env`
- Keep `${VAR:-default}` interpolation for critical overrides
- Allows defaults while still reading from root config

```yaml
services:
  api:
    env_file: ../../.env
    environment:
      # Override with defaults if not in .env
      PORT: ${PORT:-8080}
      DATABASE_URL: ${DATABASE_URL:-postgres://...}
```

---

## Variable Naming Convention

### ✅ Decision: Duplicate in Root (Option A)

Both server and client variable names exist in root `.env`:

| Root Variable | Used By |
|--------------|---------|
| `DEFAULT_TENANT_ID` | Server |
| `EXPO_PUBLIC_TENANT_ID` | Client |

This provides clarity and avoids complex mapping.

---

## Environment Variables Inventory (Updated)

### Database (Postgres)

| Variable | Default | Used By |
|----------|---------|---------|
| `POSTGRES_USER` | `postgres` | Docker, Server |
| `POSTGRES_PASSWORD` | `password` | Docker, Server |
| `POSTGRES_DB` | `quester` | Docker, Server |
| `POSTGRES_HOST` | `localhost` | Server |
| `POSTGRES_PORT` | `5432` | Docker, Server |
| `DATABASE_URL` | (constructed) | Server |

### Cache (Redis)

| Variable | Default | Used By |
|----------|---------|---------|
| `REDIS_URL` | `redis://localhost:6379` | Server |
| `REDIS_PORT` | `6379` | Docker |

### Server

| Variable | Default | Used By |
|----------|---------|---------|
| `PORT` | `8080` | Server |
| `API_PORT` | `8080` | Docker |
| `ENVIRONMENT` | `development` | Server, Docker |
| `LOG_LEVEL` | `info` | Server |
| `FRONTEND_URL` | `http://localhost:3000` | Server |
| `DEFAULT_TENANT_ID` | `00000000-0000-0000-0000-000000000001` | Server |

### Authentication (JWT)

| Variable | Default | Used By |
|----------|---------|---------|
| `JWT_SECRET` | `development-secret-key-min-32-chars!!` | Server |
| `JWT_EXPIRY` | `24h` | Server |
| `JWT_REFRESH_EXPIRY` | `168h` | Server |

### OAuth

| Variable | Default | Used By |
|----------|---------|---------|
| `GOOGLE_CLIENT_ID` | (empty) | Server, Client |
| `APPLE_CLIENT_ID` | (empty) | Server |
| `APPLE_TEAM_ID` | (empty) | Server |
| `APPLE_KEY_ID` | (empty) | Server |

### Email (Resend)

| Variable | Default | Used By |
|----------|---------|---------|
| `RESEND_API_KEY` | (empty) | Server |
| `RESEND_FROM_ADDRESS` | `noreply@quester.app` | Server |
| `RESEND_FROM_NAME` | `Quester` | Server |

### Streaming

| Variable | Default | Used By |
|----------|---------|---------|
| `RTMP_SERVER_URL` | (empty) | Server |

### Storage (S3/Cloudflare R2)

| Variable | Default | Used By |
|----------|---------|---------|
| `S3_BUCKET` | (empty) | Server |
| `S3_REGION` | `auto` | Server |
| `S3_ENDPOINT` | (empty) | Server |
| `AWS_ACCESS_KEY_ID` | (empty) | Server |
| `AWS_SECRET_ACCESS_KEY` | (empty) | Server |

### SSL/TLS

| Variable | Default | Used By |
|----------|---------|---------|
| `SSL_ENABLED` | `false` | Server |
| `SSL_CERT_PATH` | (empty) | Server |
| `SSL_KEY_PATH` | (empty) | Server |

### CDN/Assets

| Variable | Default | Used By |
|----------|---------|---------|
| `CDN_URL` | (empty) | Server, Client |
| `ASSET_PREFIX` | (empty) | Client |

### Push Notifications

| Variable | Default | Used By |
|----------|---------|---------|
| `FCM_SERVER_KEY` | (empty) | Server |
| `APNS_KEY_ID` | (empty) | Server |
| `APNS_TEAM_ID` | (empty) | Server |

### Payments (Razorpay)

| Variable | Default | Used By |
|----------|---------|---------|
| `RAZORPAY_KEY_ID` | (empty) | Server |
| `RAZORPAY_SECRET` | (empty) | Server |
| `RAZORPAY_WEBHOOK_SECRET` | (empty) | Server |

### Client (Expo)

| Variable | Default | Used By |
|----------|---------|---------|
| `EXPO_PUBLIC_API_URL` | `http://localhost:8080/api/v1` | Client |
| `EXPO_PUBLIC_TENANT_ID` | `00000000-0000-0000-0000-000000000001` | Client |
| `EXPO_PUBLIC_DEV_BYPASS_AUTH` | `false` | Client |
| `EXPO_PUBLIC_GOOGLE_CLIENT_ID` | (empty) | Client |

### Monitoring

| Variable | Default | Used By |
|----------|---------|---------|
| `GF_SECURITY_ADMIN_PASSWORD` | `admin` | Grafana |
| `GF_USERS_ALLOW_SIGN_UP` | `false` | Grafana |
| `SENTRY_DSN` | (empty) | Server, Client |

---

## Proposed File Structure

```
quester/
├── .env                    # Master config (source of truth)
├── .env.example            # Template with all variables documented
├── scripts/
│   └── sync-env.sh         # Generates component .env files
├── client/
│   └── .env                # Generated from root (EXPO_PUBLIC_*)
├── server/
│   └── .env                # Generated from root (server vars)
└── settings/docker/
    └── docker-compose.yml  # Uses env_file + interpolation
```

---

## Implementation Notes

1. **Root `.env`**: Single file with all 45+ variables
2. **`.env.example`**: Documented template with comments for each section
3. **Sync Script**: Shell script that parses root and generates component files
4. **Docker-compose**: Hybrid approach with `env_file` and interpolation fallbacks
5. **Gitignore**: All `.env` files ignored; only `.env.example` tracked
6. **CI/CD**: Validate that generated files match expected format

---

## Multi-Tenancy Considerations

- `DEFAULT_TENANT_ID` (server) and `EXPO_PUBLIC_TENANT_ID` (client) both in root
- Both should have the same value for consistency
- Sync script can validate they match

---

## Security Notes

- `.env` files should **NEVER** be committed
- Use `.env.example` as template (no real secrets)
- Production secrets should use secret managers (AWS Secrets Manager, etc.)
- `JWT_SECRET` must be at least 32 characters
- Payment keys (`RAZORPAY_*`) are highly sensitive

---

## Clarified Decisions Summary

| Question | Decision |
|----------|----------|
| Sync Strategy | **B) Generated Files** - Script auto-generates |
| Docker Integration | **C) Hybrid** - env_file + interpolation |
| Variable Naming | **A) Duplicate** - Both server and client names in root |
| Additional Variables | **Yes** - SSL, CDN, S3, Push, Payments included |
| Template Files | **A) Single** - One `.env.example` with comments |

---

**Status: ✅ CLARIFIED - Ready for Planning**
