# Feature: Docker Configuration Refactor & Improvement

## Overview

Consolidate all Docker-related configuration files into `settings/docker/` to maintain a clean root directory structure. Implement a Dockerfile for the client (Expo Web) to enable full-stack containerization.

## User Stories

- As a developer, I want all Docker files in one place (`settings/docker`) so that the project root remains clean.
- As a frontend developer, I want a Docker setup for the client (web) so that I can run the full stack in containers.
- As a DevOps engineer, I want optimized Docker builds so that deployment is fast and secure.

## Acceptance Criteria

- [ ] `server/Dockerfile` moved to `settings/docker/server.Dockerfile`.
- [ ] New `settings/docker/client.Dockerfile` created for Expo Web.
- [ ] `settings/docker/docker-compose.yml` updated to reflect new file paths.
- [ ] `make docker` (or equivalent) command runs successfully with new structure.
- [ ] Client container serves the web application.

## Affected Modules

- `settings/docker`: Central location for all Docker configs.
- `server`: Dockerfile removed.
- `client`: New Docker support (via `settings/docker`).

## Technical Design

### 1. Server Dockerfile Migration

- **Source**: `server/Dockerfile`
- **Destination**: `settings/docker/server.Dockerfile`
- **Build Context**: `server/` (unchanged)
- **Compose Config**:

  ```yaml
  api:
    build:
      context: ../../server
      dockerfile: ../settings/docker/server.Dockerfile
  ```

### 2. Client Dockerfile Spec

- **Destination**: `settings/docker/client.Dockerfile`
- **Base Image**: `node:20-alpine` -> `nginx:alpine` (Multi-stage)
- **Build Stage**:
  - Install dependencies (`npm install`)
  - Build web bundle (`npx expo export -p web`)
- **Runtime Stage**:
  - Copy `dist/` to Nginx html directory
  - Expose port 80
- **Compose Config**:

  ```yaml
  client:
    build:
      context: ../../client
      dockerfile: ../settings/docker/client.Dockerfile
    ports:
      - "3000:80"
  ```

### 3. Docker Compose Updates

- Add `client` service.
- Update `api` build path.
- Verify `prometheus` and `grafana` paths remain correct.

## Open Questions

- Should we add a development mode for client (using `expo start`) or only production build?
  - *Assumption*: Production build for `client` container unless requested otherwise, as React Native dev usually requires interactive CLI.

## Multi-Tenancy Considerations

- None (Infrastructure change).
