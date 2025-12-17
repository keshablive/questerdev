#!/bin/bash

# Quester Local Development Environment Script
# Usage: ./local-dev.sh [up|down|logs|rebuild]

set -e

SCRIPT_DIR="$(dirname "$0")"
COMPOSE_FILE="${SCRIPT_DIR}/../docker/docker-compose.yml"
PROJECT_NAME="quester"

case "${1:-up}" in
    up)
        echo "🚀 Starting Quester local development environment..."
        docker-compose -f "${COMPOSE_FILE}" -p "${PROJECT_NAME}" up -d
        echo ""
        echo "✅ Services started!"
        echo ""
        echo "📦 Running services:"
        docker-compose -f "${COMPOSE_FILE}" -p "${PROJECT_NAME}" ps
        echo ""
        echo "🔗 Endpoints:"
        echo "   API:      http://localhost:8080"
        echo "   Postgres: localhost:5432"
        echo "   Redis:    localhost:6379"
        echo ""
        echo "📋 Commands:"
        echo "   View logs:  ./local-dev.sh logs"
        echo "   Stop:       ./local-dev.sh down"
        echo "   Rebuild:    ./local-dev.sh rebuild"
        ;;

    down)
        echo "🛑 Stopping Quester local development environment..."
        docker-compose -f "${COMPOSE_FILE}" -p "${PROJECT_NAME}" down
        echo "✅ Services stopped!"
        ;;

    logs)
        echo "📋 Showing logs (Ctrl+C to exit)..."
        docker-compose -f "${COMPOSE_FILE}" -p "${PROJECT_NAME}" logs -f
        ;;

    rebuild)
        echo "🔄 Rebuilding and restarting services..."
        docker-compose -f "${COMPOSE_FILE}" -p "${PROJECT_NAME}" down
        docker-compose -f "${COMPOSE_FILE}" -p "${PROJECT_NAME}" build --no-cache
        docker-compose -f "${COMPOSE_FILE}" -p "${PROJECT_NAME}" up -d
        echo "✅ Services rebuilt and started!"
        ;;

    ps|status)
        docker-compose -f "${COMPOSE_FILE}" -p "${PROJECT_NAME}" ps
        ;;

    *)
        echo "Usage: $0 [up|down|logs|rebuild|ps]"
        echo ""
        echo "Commands:"
        echo "  up      - Start all services"
        echo "  down    - Stop all services"
        echo "  logs    - View service logs"
        echo "  rebuild - Rebuild and restart services"
        echo "  ps      - Show service status"
        exit 1
        ;;
esac
