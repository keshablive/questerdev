package integration

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"quester/internal/shared/database"
	"quester/internal/shared/events"
	sharedRedis "quester/internal/shared/redis"

	goRedis "github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/gorm"
)

// TestSuite holds integration test dependencies
type TestSuite struct {
	DB          *gorm.DB
	Redis       *goRedis.Client
	EventBus    *events.EventBus
	pgContainer *postgres.PostgresContainer
	rcContainer *redis.RedisContainer
}

// SetupTestDB creates a new test database container
func SetupTestDB(ctx context.Context) (*postgres.PostgresContainer, *gorm.DB, error) {
	// Start Postgres container
	pgContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("quester_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(5*time.Second)),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to start postgres container: %w", err)
	}

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get connection string: %w", err)
	}

	// Set env for database package
	os.Setenv("DATABASE_URL", connStr)

	// Connect using our database package to ensure consistent config
	db, err := database.Connect(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to test database: %w", err)
	}

	return pgContainer, db, nil
}

// SetupTestRedis creates a new test redis container
func SetupTestRedis(ctx context.Context) (*redis.RedisContainer, *goRedis.Client, error) {
	// Start Redis container
	rcContainer, err := redis.Run(ctx,
		"redis:7-alpine",
		redis.WithSnapshotting(10, 1),
		redis.WithLogLevel(redis.LogLevelVerbose),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to start redis container: %w", err)
	}

	endpoint, err := rcContainer.ConnectionString(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get redis connection string: %w", err)
	}

	// Connect
	os.Setenv("REDIS_URL", endpoint)
	client, err := sharedRedis.Connect(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to test redis: %w", err)
	}

	return rcContainer, client, nil
}

// SetupIntegrationTest sets up a full integration test environment
func SetupIntegrationTest(t *testing.T) *TestSuite {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	// Setup Postgres
	pgContainer, db, err := SetupTestDB(ctx)
	if err != nil {
		t.Fatalf("Failed to setup test database: %v", err)
	}

	// Setup Redis
	rcContainer, client, err := SetupTestRedis(ctx)
	if err != nil {
		t.Fatalf("Failed to setup test redis: %v", err)
	}

	// Setup EventBus
	eventBus := events.NewEventBus(client)

	// Register cleanup
	t.Cleanup(func() {
		if err := pgContainer.Terminate(ctx); err != nil {
			log.Printf("failed to terminate postgres container: %s", err)
		}
		if err := rcContainer.Terminate(ctx); err != nil {
			log.Printf("failed to terminate redis container: %s", err)
		}
	})

	return &TestSuite{
		DB:          db,
		Redis:       client,
		EventBus:    eventBus,
		pgContainer: pgContainer,
		rcContainer: rcContainer,
	}
}
