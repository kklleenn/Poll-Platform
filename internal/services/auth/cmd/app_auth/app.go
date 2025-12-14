package app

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
	"github.com/redis/go-redis/v9"
	"gitlab.crja72.ru/16-go/poll-platform/internal/proto/auth"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/config"
	grpc_auth "gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/delivery/grpc_auth"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/repository/postgres"
	redisrepo "gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/repository/redis"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/usecase"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	grpcserver "google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func Run() {
	logger, err := zap.NewProduction()
	if err != nil {
		logger.Fatal("failed to create logger", zap.Error(err))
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

	log.Println("Connected to PostgreSQL")

	redisClient, err := connectRedis(cfg.Redis)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()

	log.Println("Connected to Redis")

	userRepo, err := postgres.NewUserRepository(db)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	sessionRepo := redisrepo.NewSessionRepository(redisClient)
	blacklistRepo := redisrepo.NewBlacklistRepository(redisClient)

	tokenUC := usecase.NewTokenUseCase(
		cfg.JWT.AccessSecret,
		cfg.JWT.RefreshSecret,
		cfg.JWT.AccessTTL,
		cfg.JWT.RefreshTTL,
		blacklistRepo,
	)

	authUC := usecase.NewAuthUseCase(userRepo, sessionRepo, tokenUC)

	authHandler := grpc_auth.NewAuthHandler(authUC)

	grpcServer := grpcserver.NewServer(
		grpcserver.MaxRecvMsgSize(10*1024*1024),
		grpcserver.MaxSendMsgSize(10*1024*1024),
		grpc.ChainUnaryInterceptor(authHandler.RegistLoggerInterceptor(logger), authHandler.LoggingInterceptor()),
	)

	auth.RegisterAuthServiceServer(grpcServer, authHandler)

	reflection.Register(grpcServer)

	listener, err := net.Listen("tcp", cfg.Server.ServerAddress())
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	log.Printf("Auth Service is running on %s", cfg.Server.ServerAddress())

	go func() {
		if err := grpcServer.Serve(listener); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down Auth Service...")

	grpcServer.GracefulStop()

	log.Println("Auth Service stopped gracefully")
}

func connectPostgres(cfg config.DatabaseConfig) (*sql.DB, error) {
	var db *sql.DB
	var err error

	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", cfg.DSN())
		if err != nil {
			log.Printf("Failed to open PostgreSQL connection (attempt %d/10): %v", i+1, err)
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

func connectRedis(cfg config.RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Address(),
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		MinIdleConns: 5,
	})

	for i := 0; i < 10; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, err := client.Ping(ctx).Result()
		cancel()

		if err == nil {
			return client, nil
		}

		log.Printf("Failed to ping Redis (attempt %d/10): %v", i+1, err)
		time.Sleep(3 * time.Second)
	}

	return nil, fmt.Errorf("failed to connect to Redis after 10 attempts")
}
