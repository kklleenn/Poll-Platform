package integration

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gitlab.crja72.ru/16-go/poll-platform/internal/proto/auth"
	grpchandler "gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/delivery/grpc_auth"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/repository/postgres"
	redisrepo "gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/repository/redis"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/usecase"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

const bufSize = 1024 * 1024

var (
	listener       *bufconn.Listener
	grpcServer     *grpc.Server
	authClient     auth.AuthServiceClient
	testDB         *sql.DB
	testRedis      *redis.Client
	postgresHost   string
	postgresPort   string
	redisHost      string
	redisPort      string
	pgContainer    testcontainers.Container
	redisContainer testcontainers.Container
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	log.Println("=== Starting integration test setup ===")

	log.Println("Starting PostgreSQL container...")
	pg, err := startPostgresContainer(ctx)
	if err != nil {
		log.Fatalf("Failed to start PostgreSQL: %v", err)
	}
	pgContainer = pg
	log.Println("PostgreSQL container started")

	log.Println("Starting Redis container...")
	rd, err := startRedisContainer(ctx)
	if err != nil {
		log.Fatalf("Failed to start Redis: %v", err)
	}
	redisContainer = rd
	log.Println("Redis container started")

	log.Println("Connecting to databases...")
	if err := setupDatabases(); err != nil {
		log.Fatalf("Failed to setup databases: %v", err)
	}
	log.Println("Databases connected")

	log.Println("Starting gRPC server...")
	if err := startGRPCServer(); err != nil {
		log.Fatalf("Failed to start gRPC server: %v", err)
	}
	log.Println("gRPC server started")

	log.Println("=== Running tests ===")
	code := m.Run()

	log.Println("=== Cleaning up ===")
	teardown(ctx)

	os.Exit(code)
}

func startPostgresContainer(ctx context.Context) (testcontainers.Container, error) {
	req := testcontainers.ContainerRequest{
		Image:        "postgres:15-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "testuser",
			"POSTGRES_PASSWORD": "testpass",
			"POSTGRES_DB":       "testdb",
		},
		WaitingFor: wait.ForAll(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(90*time.Second),
			wait.ForListeningPort("5432/tcp").
				WithStartupTimeout(90*time.Second),
		),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to start container: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get host: %w", err)
	}

	port, err := container.MappedPort(ctx, "5432")
	if err != nil {
		return nil, fmt.Errorf("failed to get port: %w", err)
	}

	postgresHost = host
	postgresPort = port.Port()

	log.Printf("PostgreSQL mapped to %s:%s", postgresHost, postgresPort)

	time.Sleep(2 * time.Second)

	return container, nil
}

func startRedisContainer(ctx context.Context) (testcontainers.Container, error) {
	req := testcontainers.ContainerRequest{
		Image:        "redis:7-alpine",
		ExposedPorts: []string{"6379/tcp"},
		WaitingFor: wait.ForLog("Ready to accept connections").
			WithStartupTimeout(30 * time.Second),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to start container: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get host: %w", err)
	}

	port, err := container.MappedPort(ctx, "6379")
	if err != nil {
		return nil, fmt.Errorf("failed to get port: %w", err)
	}

	redisHost = host
	redisPort = port.Port()

	log.Printf("Redis mapped to %s:%s", redisHost, redisPort)

	return container, nil
}

func setupDatabases() error {
	var err error

	dsn := fmt.Sprintf(
		"host=%s port=%s user=testuser password=testpass dbname=testdb sslmode=disable",
		postgresHost, postgresPort,
	)

	log.Printf("Opening PostgreSQL connection: %s", dsn)

	testDB, err = sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("failed to open PostgreSQL: %w", err)
	}

	maxRetries := 30
	retryDelay := 1 * time.Second

	log.Println("Waiting for PostgreSQL to be ready...")
	for i := 0; i < maxRetries; i++ {
		err = testDB.Ping()
		if err == nil {
			log.Println("PostgreSQL connection successful!")
			break
		}

		if i < maxRetries-1 {
			log.Printf("PostgreSQL not ready yet (attempt %d/%d): %v", i+1, maxRetries, err)
			time.Sleep(retryDelay)
			continue
		}
	}

	if err != nil {
		return fmt.Errorf("failed to ping PostgreSQL after %d attempts: %w", maxRetries, err)
	}

	log.Println("Applying migrations...")
	if err := applyMigrations(testDB); err != nil {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}
	log.Println("Migrations applied successfully")

	log.Println("Connecting to Redis...")
	testRedis = redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", redisHost, redisPort),
	})

	maxRetriesRedis := 20
	for i := 0; i < maxRetriesRedis; i++ {
		err = testRedis.Ping(context.Background()).Err()
		if err == nil {
			log.Println("Redis connection successful!")
			break
		}

		if i < maxRetriesRedis-1 {
			log.Printf("Redis not ready yet (attempt %d/%d)", i+1, maxRetriesRedis)
			time.Sleep(500 * time.Millisecond)
			continue
		}
	}

	if err != nil {
		return fmt.Errorf("failed to ping Redis after %d attempts: %w", maxRetriesRedis, err)
	}

	return nil
}

func applyMigrations(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
		
		CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			login VARCHAR(100) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			name VARCHAR(255) NOT NULL,
			role VARCHAR(50) NOT NULL DEFAULT 'user',
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			last_login_at TIMESTAMP WITH TIME ZONE
		);
		
		CREATE INDEX IF NOT EXISTS idx_users_login ON users(login);
		CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
		CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at);
	`)

	return err
}

func startGRPCServer() error {
	userRepo, err := postgres.NewUserRepository(testDB)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	sessionRepo := redisrepo.NewSessionRepository(testRedis)
	blacklistRepo := redisrepo.NewBlacklistRepository(testRedis)

	tokenUC := usecase.NewTokenUseCase(
		"test-access-secret",
		"test-refresh-secret",
		15*time.Minute,
		7*24*time.Hour,
		blacklistRepo,
	)

	authUC := usecase.NewAuthUseCase(userRepo, sessionRepo, tokenUC)
	authHandler := grpchandler.NewAuthHandler(authUC)

	listener = bufconn.Listen(bufSize)
	grpcServer = grpc.NewServer()
	auth.RegisterAuthServiceServer(grpcServer, authHandler)

	go func() {
		if err := grpcServer.Serve(listener); err != nil {
			log.Printf("gRPC server error: %v", err)
		}
	}()

	conn, err := grpc.DialContext(
		context.Background(),
		"bufnet",
		grpc.WithContextDialer(bufDialer),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return fmt.Errorf("failed to dial bufnet: %w", err)
	}

	authClient = auth.NewAuthServiceClient(conn)

	return nil
}

func bufDialer(context.Context, string) (net.Conn, error) {
	return listener.Dial()
}

func teardown(ctx context.Context) {
	if grpcServer != nil {
		grpcServer.Stop()
	}

	if testDB != nil {
		testDB.Close()
	}

	if testRedis != nil {
		testRedis.Close()
	}

	if pgContainer != nil {
		pgContainer.Terminate(ctx)
	}

	if redisContainer != nil {
		redisContainer.Terminate(ctx)
	}

	log.Println("Cleanup complete")
}

func cleanDatabase(t *testing.T) {
	t.Helper()

	_, err := testDB.Exec("TRUNCATE TABLE users CASCADE")
	if err != nil {
		t.Fatalf("Failed to clean database: %v", err)
	}

	err = testRedis.FlushDB(context.Background()).Err()
	if err != nil {
		t.Fatalf("Failed to clean Redis: %v", err)
	}
}
