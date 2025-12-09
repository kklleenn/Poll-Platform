package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	_ "github.com/lib/pq"
	pb "gitlab.crja72.ru/16-go/poll-platform/internal/proto/poll"
	config "gitlab.crja72.ru/16-go/poll-platform/internal/services/poll/internal/config"
	handlers "gitlab.crja72.ru/16-go/poll-platform/internal/services/poll/internal/handlers"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/poll/internal/repository"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const (
	shutdownTimeout = 5 * time.Second
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		logger.Fatal("failed to create logger", zap.Error(err))
	}
	defer logger.Sync()
	server, err := New(logger)
	server.DB.CreateTable(context.Background())
	if err != nil {
		logger.Fatal("failed to create server", zap.Error(err))
	}
	lis, err := net.Listen("tcp", ":"+fmt.Sprint(server.Config.Server.Port))
	if err != nil {
		logger.Fatal("failed to listen", zap.Error(err))
	}
	grpcserver := grpc.NewServer(grpc.ChainUnaryInterceptor(server.RegistLoggerInterceptor(logger), server.LoggingInterceptor()))
	pb.RegisterPollServiceServer(grpcserver, server)
	reflection.Register(grpcserver)

	mux := runtime.NewServeMux()
	err = pb.RegisterPollServiceHandlerFromEndpoint(context.Background(), mux, ":"+fmt.Sprint(server.Config.Server.Port), []grpc.DialOption{grpc.WithInsecure()})
	if err != nil {
		logger.Fatal("failed to start gateway", zap.Error(err))
	}
	httpserver := http.Server{
		Addr:    ":" + fmt.Sprint(server.Config.Server.Http_Port),
		Handler: mux,
	}
	wg := sync.WaitGroup{}
	wg.Add(2)
	logger.Info("HTTP Order Service is running on port " + fmt.Sprint(server.Config.Server.Http_Port) + "...")
	go func() {
		defer wg.Done()
		if err := httpserver.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("failed to serve:", zap.Error(err))
		}
	}()
	logger.Info("gPRC Order Service is running on port " + fmt.Sprint(server.Config.Server.Port) + "...")
	go func() {
		defer wg.Done()

		if err := grpcserver.Serve(lis); err != nil {
			logger.Fatal("failed to serve:", zap.Error(err))
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	logger.Info("Shutdown signal received, starting graceful shutdown...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := httpserver.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown error", zap.Error(err))
	}
	grpcserver.GracefulStop()
	wg.Wait()

	logger.Info("Server Stopped")
}

func New(logger *zap.Logger) (*handlers.PollService, error) {
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("Failed to load config: %v", zap.Error(err))
	}

	db, err := connectPostgres(cfg.Database, logger)
	if err != nil {
		logger.Sugar().Fatalf("Failed to connect to PostgreSQL: %v", err)
	}

	logger.Sugar().Infof("Connected to PostgreSQL")

	return &handlers.PollService{DB: &repository.PollDataBase{DB: db}, Config: cfg}, nil
}

func connectPostgres(cfg config.DatabaseConfig, logger *zap.Logger) (*sql.DB, error) {
	for i := 0; i < 10; i++ {
		db, err := sql.Open("postgres", cfg.DSN())
		if err != nil {
			logger.Sugar().Infof("Failed to open PostgreSQL connection (attempt %d/10): %v", i+1, err)
			time.Sleep(3 * time.Second)
			continue
		}

		err = db.Ping()

		if err != nil {
			logger.Sugar().Infof("Failed to ping PostgreSQL (attempt %d/10): %v", i+1, err)
			db.Close()
			time.Sleep(3 * time.Second)
			continue
		}

		db.SetMaxOpenConns(25)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(5 * time.Minute)

		return db, nil
	}

	return nil, fmt.Errorf("failed to connect to PostgreSQL after 10 attempts")
}
