# Feature: DevOps & Kubernetes Improvements

## Overview

Enhance the existing Docker and Kubernetes infrastructure to ensure production readiness, reliability, and automated scaling. This includes optimizing container builds, implementing robust K8s manifests, and setting up GitOps workflows.

## User Stories

- As a DevOps engineer, I want optimized Docker images (small size, fast build) to reduce deployment time and cost.
- As a developer, I want a local Kubernetes setup (Minikube/Kind) that mirrors production to verify deployments locally.
- As an SRE, I want health checks, resource limits, and auto-scaling configured to ensure system stability.

## Acceptance Criteria

- [ ] Docker images used multi-stage builds and are optimized (alpine based).
- [ ] `.dockerignore` files added to root, client, and server to exclude unnecessary files.
- [ ] Kubernetes manifests for `Deployment`, `Service`, `Ingress`, and `ConfigMap` created/updated in `settings/k8s/`.
- [ ] HPA (Horizontal Pod Autoscaler) configured for the API service.
- [ ] Helm Chart (optional) or Kustomize setup for environment management.
- [ ] Readiness and Liveness probes configured in Kubernetes.

## Affected Modules

- `settings/docker`: Optimization of Dockerfiles.
- `settings/k8s`: Creation/Update of K8s manifests.
- Root: Addition of `.dockerignore`.

## Technical Design

### 1. Docker Optimization

- **.dockerignore**: Exclude `.git`, `node_modules`, `tmp`, `tests`, `docs`.
- **Server Dockerfile**:
  - **Base**: `golang:1.24-alpine`
  - **Target: dev**: Installs `air` for live reload, mounts code volume.
  - **Target: prod**: Multi-stage build (builder -> runner), strips debug info (`-s -w`), runs as non-root.
- **Client Dockerfile**:
  - **Base**: `node:20-alpine`
  - **Target: dev**: Runs `npx expo start --web`, mounts code volume.
  - **Target: prod**: Multi-stage build (builder -> nginx:alpine), optimized static assets.

### 2. Kubernetes Manifests (Kustomize)

- **Structure**: `settings/k8s`
  - `base/`: Common resources (Deployment, Service, ConfigMap)
  - `overlays/dev/`: Development specific (Host volumes, NodePort/LoadBalancer)
  - `overlays/prod/`: Production specific (Resource quotas, HPA, Ingress)
- **Base Components**:
  - `namespace.yaml`: `quester` namespace
  - `deployment.yaml`: API and Client deployments
  - `service.yaml`: Internal ClusterIP services
- **Ingress**: Nginx Ingress Controller for routing (prod).
- **Secrets**: Provide `secrets.example.yaml` for manual creation/sops injection.

### 3. Development Workflow (Dev Overlay)

- **Host Volume Mounting**: Map local source code to container for live reload (requires Minikube mount/Docker Desktop).
- **Expose**: NodePort or LoadBalancer for direct access.

### 4. Production Workflow (Prod Overlay)

- **High Availability**: HPA (Horizontal Pod Autoscaler) targeting 50% CPU.
- **Resource Limits**: Strict CPU/Memory requests and limits.
- **Security**: `securityContext` enforcing non-root user.

### 5. CI/CD (Future Scope)

- GitHub Actions pipeline to build and push images to registry.

## Security Considerations

- Run containers as non-root user (already in Dockerfile, ensure enforcement in K8s `securityContext`).
- Use Secrets for sensitive data, not ConfigMaps or Env vars directly.

## Open Questions

- Do you have a specific Kubernetes cluster provider (EKS, GKE, DigitalOcean) or just local testing?
  - *Assumption*: Standard K8s manifests compatible with any provider.
