# Settings & Infrastructure

This directory contains infrastructure configuration for the Quester project.

## Structure

```
settings/
├── docker/
│   └── docker-compose.yml    # Local development environment
├── k8s/
│   ├── base/                 # Base Kubernetes manifests
│   │   ├── namespace.yaml
│   │   ├── configmap.yaml
│   │   ├── secret.yaml
│   │   ├── deployment.yaml
│   │   ├── service.yaml
│   │   ├── ingress.yaml
│   │   ├── hpa.yaml
│   │   └── kustomization.yaml
│   └── overlays/
│       ├── development/      # Dev environment overlay
│       └── production/       # Prod environment overlay
└── scripts/
    ├── build.sh              # Build Docker image
    ├── deploy.sh             # Deploy to Kubernetes
    └── local-dev.sh          # Local development helper
```

## Quick Start

### Local Development with Docker Compose

```bash
# Start development services (PostgreSQL + Redis + API)
./settings/scripts/local-dev.sh up

# View logs
./settings/scripts/local-dev.sh logs

# Stop services
./settings/scripts/local-dev.sh down

# Rebuild after code changes
./settings/scripts/local-dev.sh rebuild
```

### Building Docker Image

```bash
# Build with latest tag
./settings/scripts/build.sh

# Build with specific tag
./settings/scripts/build.sh v1.0.0

# Build with custom registry
REGISTRY=your-registry.com/quester ./settings/scripts/build.sh v1.0.0
```

### Kubernetes Deployment

```bash
# Deploy to development
./settings/scripts/deploy.sh development

# Deploy to production
./settings/scripts/deploy.sh production v1.0.0

# Manual deployment with kubectl
kubectl apply -k settings/k8s/overlays/development/
```

## Configuration

### Environment Variables

See `server/.env.example` for all available environment variables.

Key variables:

- `DATABASE_URL` - PostgreSQL connection string
- `REDIS_URL` - Redis connection string
- `JWT_SECRET` - JWT signing secret (min 32 chars)
- `RESEND_API_KEY` - Email service API key
- `FRONTEND_URL` - Frontend URL for email links

### Kubernetes Secrets

For production, **do not** commit secrets to the repository. Use:

```bash
# Create secrets via kubectl
kubectl create secret generic quester-api-secrets \
  --namespace=quester-prod \
  --from-literal=DATABASE_URL='postgres://...' \
  --from-literal=JWT_SECRET='...'

# Or use external secrets manager (recommended)
# - AWS Secrets Manager
# - HashiCorp Vault
# - Azure Key Vault
```

## Architecture

```
                    ┌─────────────────┐
                    │  Load Balancer  │
                    │   (Ingress)     │
                    └────────┬────────┘
                             │
                    ┌────────▼────────┐
                    │   Quester API   │
                    │   (2+ replicas) │
                    └────────┬────────┘
                             │
           ┌─────────────────┼─────────────────┐
           │                 │                 │
   ┌───────▼───────┐ ┌───────▼───────┐ ┌───────▼───────┐
   │   PostgreSQL  │ │     Redis     │ │    Resend     │
   │   (Database)  │ │    (Cache)    │ │   (Email)     │
   └───────────────┘ └───────────────┘ └───────────────┘
```

## Monitoring (Coming Soon)

- Prometheus metrics at `/metrics`
- Grafana dashboards
- Sentry error tracking
