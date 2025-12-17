package metrics

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// HTTPRequestsTotal counts total HTTP requests
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	// HTTPRequestDuration measures request duration
	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	// HTTPRequestsInFlight tracks concurrent requests
	HTTPRequestsInFlight = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "http_requests_in_flight",
			Help: "Number of HTTP requests currently being processed",
		},
	)

	// ActiveWebSocketConnections tracks WebSocket connections
	ActiveWebSocketConnections = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "websocket_connections_active",
			Help: "Number of active WebSocket connections",
		},
	)

	// DatabaseQueryDuration measures database query times
	DatabaseQueryDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "database_query_duration_seconds",
			Help:    "Database query duration in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0},
		},
		[]string{"operation", "table"},
	)

	// RedisOperationsTotal counts Redis operations
	RedisOperationsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "redis_operations_total",
			Help: "Total number of Redis operations",
		},
		[]string{"operation", "status"},
	)

	// TenantRequestsTotal counts requests per tenant
	TenantRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "tenant_requests_total",
			Help: "Total requests per tenant",
		},
		[]string{"tenant_id"},
	)

	// AuthAttemptsTotal counts authentication attempts
	AuthAttemptsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "auth_attempts_total",
			Help: "Total authentication attempts",
		},
		[]string{"type", "status"},
	)

	// EventsPublishedTotal counts published events
	EventsPublishedTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "events_published_total",
			Help: "Total events published",
		},
		[]string{"event_type"},
	)

	// QuestCompletionsTotal counts quest completions
	QuestCompletionsTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "quest_completions_total",
			Help: "Total quest completions",
		},
	)

	// XPAwardedTotal tracks total XP awarded
	XPAwardedTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "xp_awarded_total",
			Help: "Total XP awarded to users",
		},
	)
)

// Middleware returns a Fiber middleware that collects metrics
func Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Skip metrics endpoint
		if c.Path() == "/metrics" || c.Path() == "/health" {
			return c.Next()
		}

		start := time.Now()
		HTTPRequestsInFlight.Inc()

		// Continue with request
		err := c.Next()

		// Record metrics
		duration := time.Since(start).Seconds()
		status := strconv.Itoa(c.Response().StatusCode())
		path := normalizePath(c.Route().Path)

		HTTPRequestsTotal.WithLabelValues(c.Method(), path, status).Inc()
		HTTPRequestDuration.WithLabelValues(c.Method(), path).Observe(duration)
		HTTPRequestsInFlight.Dec()

		// Track tenant if available
		if tenantID := c.Locals("tenantID"); tenantID != nil {
			if tid, ok := tenantID.(string); ok && tid != "" {
				TenantRequestsTotal.WithLabelValues(tid).Inc()
			}
		}

		return err
	}
}

// Handler returns the Prometheus HTTP handler for /metrics endpoint
func Handler() fiber.Handler {
	return adaptor.HTTPHandler(promhttp.Handler())
}

// normalizePath normalizes path for metrics (removes IDs)
func normalizePath(path string) string {
	if path == "" {
		return "/"
	}
	return path
}

// RecordAuthAttempt records an authentication attempt
func RecordAuthAttempt(authType, status string) {
	AuthAttemptsTotal.WithLabelValues(authType, status).Inc()
}

// RecordDatabaseQuery records a database query duration
func RecordDatabaseQuery(operation, table string, duration time.Duration) {
	DatabaseQueryDuration.WithLabelValues(operation, table).Observe(duration.Seconds())
}

// RecordRedisOperation records a Redis operation
func RecordRedisOperation(operation, status string) {
	RedisOperationsTotal.WithLabelValues(operation, status).Inc()
}

// RecordEventPublished records a published event
func RecordEventPublished(eventType string) {
	EventsPublishedTotal.WithLabelValues(eventType).Inc()
}

// RecordQuestCompletion records a quest completion
func RecordQuestCompletion() {
	QuestCompletionsTotal.Inc()
}

// RecordXPAwarded records XP awarded
func RecordXPAwarded(amount int) {
	XPAwardedTotal.Add(float64(amount))
}

// IncrementWebSocketConnections increments WebSocket connection count
func IncrementWebSocketConnections() {
	ActiveWebSocketConnections.Inc()
}

// DecrementWebSocketConnections decrements WebSocket connection count
func DecrementWebSocketConnections() {
	ActiveWebSocketConnections.Dec()
}
