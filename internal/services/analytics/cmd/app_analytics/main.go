package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"
	"gitlab.crja72.ru/16-go/poll-platform/internal/proto/analytics"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/analytics/internal/config"
	grpc_analytics "gitlab.crja72.ru/16-go/poll-platform/internal/services/analytics/internal/delivery/grpc"
	usecase "gitlab.crja72.ru/16-go/poll-platform/internal/services/analytics/internal/domain/usecase"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/analytics/internal/repository"
	"gitlab.crja72.ru/16-go/poll-platform/pkg/redis"
	"go.uber.org/zap"
	grpcserver "google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatal("failed to create logger", err)
	}
	defer logger.Sync()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := connectPostgres(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer db.Close()
	logger.Info("Connected to PostgreSQL")

	redisClient, err := connectRedis(cfg.Redis, logger)
	if err != nil {
		logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisClient.Close()
	logger.Info("Connected to Redis")

	analyticsStore := repository.NewAnalyticsStore(redisClient, logger)

	analyticsRepo := repository.NewAnalyticsRepository(db, analyticsStore, logger)
	analyticsRepo.CreateTable(context.Background())

	analyticsUseCase := usecase.NewAnalyticsUseCase(analyticsRepo, logger, *analyticsStore)

	analyticsHandler := grpc_analytics.NewAnalyticsHandler(analyticsUseCase, logger)

	grpcServer := grpcserver.NewServer(
		grpcserver.MaxRecvMsgSize(10*1024*1024),
		grpcserver.MaxSendMsgSize(10*1024*1024),
	)

	analytics.RegisterAnalyticsServiceServer(grpcServer, analyticsHandler)
	reflection.Register(grpcServer)

	listener, err := net.Listen("tcp", cfg.Server.ServerAddress())
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	logger.Info("Analytics Service is running", zap.String("address", cfg.Server.ServerAddress()))

	go func() {
		if err := grpcServer.Serve(listener); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down Analytics Service...")
	grpcServer.GracefulStop()
	logger.Info("Analytics Service stopped gracefully")
}

func connectPostgres(cfg config.DatabaseConfig) (*sql.DB, error) {
	var db *sql.DB
	var err error

	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", cfg.DSN())
		if err != nil {
			log.Printf("Failed to open PostgreSQL (attempt %d/10): %v", i+1, err)
			time.Sleep(3 * time.Second)
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = db.PingContext(ctx)
		cancel()

		if err != nil {
			log.Printf("Failed to ping PostgreSQL (attempt %d/10): %v", i+1, err)
			db.Close()
			time.Sleep(3 * time.Second)
			continue
		}

		db.SetMaxOpenConns(25)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(5 * time.Minute)

		return db, nil
	}

	return nil, fmt.Errorf("failed to connect to PostgreSQL after 10 attempts: %w", err)
}

func connectRedis(cfg config.RedisConfig, logger *zap.Logger) (*redis.Client, error) {
	redisConfig := &redis.Config{
		Host:                    cfg.Host,
		Port:                    cfg.Port,
		Password:                cfg.Password,
		DB:                      cfg.DB,
		PoolSize:                20,
		MinIdleConns:            5,
		ReadTimeout:             3 * time.Second,
		WriteTimeout:            3 * time.Second,
		CircuitBreakerThreshold: 5,
		CircuitBreakerTimeout:   30 * time.Second,
	}

	client, err := redis.NewClient(context.Background(), redisConfig, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create redis client: %w", err)
	}

	return client, nil
}
