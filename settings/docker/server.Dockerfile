# Base stage
FROM golang:1.24-alpine AS base
WORKDIR /app
# Install common dependencies
RUN apk add --no-cache git ca-certificates tzdata
# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Development stage (with Air)
FROM base AS dev
# Install Air for live reload
RUN go install github.com/air-verse/air@latest
# Verify air installation and location
RUN which air
# Copy source code (optional if mounting volume, but good practice)
COPY . .
# Command to run air
CMD ["air", "-c", ".air.toml"]

# Builder stage for Production
FROM base AS builder
COPY . .
# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/quester-api ./cmd/api

# Production Runtime stage
FROM alpine:3.19 AS prod
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
# Copy binary from builder
COPY --from=builder /app/quester-api /app/quester-api
# Create non-root user
RUN adduser -D -g '' appuser
USER appuser
# Expose port
EXPOSE 8080
# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1
# Run the application
ENTRYPOINT ["/app/quester-api"]
