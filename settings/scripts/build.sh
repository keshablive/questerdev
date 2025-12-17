#!/bin/bash

# Quester API Build Script
# Usage: ./build.sh [tag]

set -e

# Configuration
REGISTRY="${REGISTRY:-quester}"
IMAGE_NAME="api"
TAG="${1:-latest}"
FULL_IMAGE="${REGISTRY}/${IMAGE_NAME}:${TAG}"

echo "🔨 Building Quester API..."
echo "   Image: ${FULL_IMAGE}"
echo ""

# Navigate to server directory
cd "$(dirname "$0")/../../server"

# Build Docker image
echo "📦 Building Docker image..."
docker build \
    --platform linux/amd64 \
    -t "${FULL_IMAGE}" \
    -f Dockerfile \
    .

echo ""
echo "✅ Build complete!"
echo "   Image: ${FULL_IMAGE}"
echo ""
echo "To push to registry:"
echo "   docker push ${FULL_IMAGE}"
echo ""
echo "To run locally:"
echo "   docker run -p 8080:8080 --env-file .env ${FULL_IMAGE}"
