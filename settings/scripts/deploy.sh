#!/bin/bash

# Quester Kubernetes Deployment Script
# Usage: ./deploy.sh [environment] [tag]

set -e

# Configuration
ENVIRONMENT="${1:-development}"
TAG="${2:-latest}"
SCRIPT_DIR="$(dirname "$0")"
K8S_DIR="${SCRIPT_DIR}/../k8s"
REGISTRY="${REGISTRY:-quester}"
IMAGE="${REGISTRY}/api:${TAG}"

echo "🚀 Deploying Quester API to Kubernetes"
echo "   Environment: ${ENVIRONMENT}"
echo "   Image: ${IMAGE}"
echo ""

# Validate environment
if [[ ! -d "${K8S_DIR}/overlays/${ENVIRONMENT}" ]]; then
    echo "❌ Error: Unknown environment '${ENVIRONMENT}'"
    echo "   Available: development, production"
    exit 1
fi

# Check kubectl
if ! command -v kubectl &> /dev/null; then
    echo "❌ Error: kubectl not found"
    exit 1
fi

# Check kustomize
if ! command -v kustomize &> /dev/null; then
    echo "⚠️  kustomize not found, using kubectl kustomize"
    KUSTOMIZE="kubectl kustomize"
else
    KUSTOMIZE="kustomize"
fi

# Build and apply
echo "📦 Building Kustomize manifests..."
cd "${K8S_DIR}/overlays/${ENVIRONMENT}"

# Update image tag
echo "🏷️  Setting image to ${IMAGE}..."
kustomize edit set image quester/api:latest="${IMAGE}" 2>/dev/null || true

# Apply to cluster
echo "🔄 Applying to Kubernetes cluster..."
${KUSTOMIZE} build . | kubectl apply -f -

# Wait for rollout
echo ""
echo "⏳ Waiting for deployment rollout..."
NAMESPACE="quester-${ENVIRONMENT:0:4}"
kubectl rollout status deployment/quester-api-${ENVIRONMENT:0:4} -n "${NAMESPACE}" --timeout=300s

echo ""
echo "✅ Deployment complete!"
echo ""
echo "📊 Status:"
kubectl get pods -n "${NAMESPACE}" -l app.kubernetes.io/name=quester-api
echo ""
echo "🌐 Service:"
kubectl get svc -n "${NAMESPACE}" -l app.kubernetes.io/name=quester-api
