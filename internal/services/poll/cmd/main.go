package main

/*
import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	pb "gitlab.crja72.ru/16-go/poll-platform/internal/proto/poll"
	"gitlab.crja72.ru/16-go/poll-platform/internal/services/poll/internal/handlers"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

const (
	shutdownTimeout = 5 * time.Second
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		logger.Fatal("failed to create logger", zap.Error(err))
	}
	server, err := handlers
	if err != nil {
		logger.Fatal("failed to create server", zap.Error(err))
	}
	lis, err := net.Listen("tcp", ":"+server.Config.GRPCPort)
	if err != nil {
		logger.Fatal("failed to listen", zap.Error(err))
	}
	grpcserver := grpc.NewServer()
	pb.RegisterPollServiceServer(grpcserver, server)

	wg := sync.WaitGroup{}
	wg.Add(1)
	logger.Info("gPRC Order Service is running on port " + server.Config.GRPCPort + "...")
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
	server.DB.Close()
	logger.Info("Server Stopped")
}
*/
