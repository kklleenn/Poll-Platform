package appresults

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	_ "github.com/lib/pq"
	pb_poll "gitlab.crja72.ru/16-go/poll-platform/internal/proto/poll"
	pb "gitlab.crja72.ru/16-go/poll-platform/internal/proto/results"
	pb_voting "gitlab.crja72.ru/16-go/poll-platform/internal/proto/voting"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/results/internal/config"
	grpc_results "gitlab.crja72.ru/16-go/poll-platform/internal/services/results/internal/delivery/grpc_results"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/results/internal/domain/usecase"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/results/internal/repository"
	"gitlab.crja72.ru/16-go/poll-platform/pkg/redis"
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
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	db, err := connectPostgres(cfg.Database)
	if err != nil {
		fmt.Printf("Failed to connect PostgreSQL: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()
	fmt.Println("Connected to PostgreSQL")

	repo := repository.NewPostgresRepository(db)
	if err := repo.CreateTable(context.Background()); err != nil {
		fmt.Printf("Failed to create table: %v\n", err)
		os.Exit(1)
	}

	votingConn, err := grpcserver.Dial(
		fmt.Sprintf("localhost:%d", 50053),
		grpcserver.WithInsecure(),
	)
	if err != nil {
		fmt.Printf("Failed to connect to Voting Service: %v\n", err)
		os.Exit(1)
	}
	defer votingConn.Close()

	pollConn, err := grpcserver.Dial(
		fmt.Sprintf("localhost:%d", 50052),
		grpcserver.WithInsecure(),
	)
	if err != nil {
		fmt.Printf("Failed to connect to Poll Service: %v\n", err)
		os.Exit(1)
	}
	defer pollConn.Close()

	votingClient := pb_voting.NewVotingServiceClient(votingConn)
	pollClient := pb_poll.NewPollServiceClient(pollConn)
	redis_cfg := redis.LoadConfig()
	client, err := redis.NewClient(context.Background(), redis_cfg, logger)
	if err != nil {
		fmt.Printf("failed to connect to poll service: %v\n", err)
		os.Exit(1)
	}
	redisClient := repository.NewResultsCache(client, logger)

	resultsUC := usecase.NewResultsUseCase(repo, pollClient, votingClient, *redisClient)
	handler := grpc_results.NewResultsHandler(resultsUC)

	lis, err := net.Listen("tcp", fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port))
	if err != nil {
		fmt.Printf("Failed to listen: %v\n", err)
		os.Exit(1)
	}

	grpcserver := grpcserver.NewServer(grpc.ChainUnaryInterceptor(handler.RegistLoggerInterceptor(logger), handler.LoggingInterceptor()))
	pb.RegisterResultsServiceServer(grpcserver, handler)
	reflection.Register(grpcserver)

	wg := sync.WaitGroup{}
	wg.Add(1)

	fmt.Printf("gRPC Results Service running on %s:%d\n", cfg.Server.Host, cfg.Server.Port)

	go func() {
		defer wg.Done()
		if err := grpcserver.Serve(lis); err != nil {
			fmt.Printf("Failed to serve: %v\n", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	fmt.Println("\n Shutdown signal received")
	grpcserver.GracefulStop()
	wg.Wait()
	fmt.Println("Server stopped")
}

func connectPostgres(cfg config.DatabaseConfig) (*sql.DB, error) {
	for i := 0; i < 10; i++ {
		db, err := sql.Open("postgres", cfg.DSN())
		if err != nil {
			fmt.Printf("Attempt %d/10: Failed to open: %v\n", i+1, err)
			time.Sleep(2 * time.Second)
			continue
		}

		if err := db.Ping(); err != nil {
			fmt.Printf("Attempt %d/10: Failed to ping: %v\n", i+1, err)
			db.Close()
			time.Sleep(2 * time.Second)
			continue
		}

		db.SetMaxOpenConns(25)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(5 * time.Minute)
		return db, nil
	}

	return nil, fmt.Errorf("failed to connect after 10 attempts")
}
