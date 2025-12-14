package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	pb_auth "gitlab.crja72.ru/16-go/poll-platform/internal/proto/auth"
	pb_poll "gitlab.crja72.ru/16-go/poll-platform/internal/proto/poll"
	pb_results "gitlab.crja72.ru/16-go/poll-platform/internal/proto/results"
	pb_voting "gitlab.crja72.ru/16-go/poll-platform/internal/proto/voting"
	appauth "gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/cmd/app_auth"
	apppoll "gitlab.crja72.ru/16-go/poll-platform/internal/services/poll/cmd/app_poll"
	appresults "gitlab.crja72.ru/16-go/poll-platform/internal/services/results/cmd/app_results"
	appvoting "gitlab.crja72.ru/16-go/poll-platform/internal/services/voting/cmd/app_voting"

	"go.uber.org/zap"
	"google.golang.org/grpc"
)

const (
	shutdownTimeout = 5 * time.Second
	default_status  = 200
	http_port       = 8080
)

func main() {
	wg := sync.WaitGroup{}
	wg.Add(4)
	go func() {
		defer wg.Done()
		apppoll.Run()
	}()
	go func() {
		defer wg.Done()
		appvoting.Run()
	}()
	go func() {
		defer wg.Done()
		appauth.Run()
	}()
	go func() {
		defer wg.Done()
		appresults.Run()
	}()
	logger, err := zap.NewProduction()
	if err != nil {
		logger.Fatal("failed to create logger", zap.Error(err))
	}
	defer logger.Sync()
	mux := runtime.NewServeMux()
	err = pb_auth.RegisterAuthServiceHandlerFromEndpoint(context.Background(), mux, ":"+fmt.Sprint(50051), []grpc.DialOption{grpc.WithInsecure()})
	if err != nil {
		logger.Fatal("failed to start gateway", zap.Error(err))
	}
	err = pb_poll.RegisterPollServiceHandlerFromEndpoint(context.Background(), mux, ":"+fmt.Sprint(50052), []grpc.DialOption{grpc.WithInsecure()})
	if err != nil {
		logger.Fatal("failed to start gateway", zap.Error(err))
	}
	err = pb_voting.RegisterVotingServiceHandlerFromEndpoint(context.Background(), mux, ":"+fmt.Sprint(50053), []grpc.DialOption{grpc.WithInsecure()})
	if err != nil {
		logger.Fatal("failed to start gateway", zap.Error(err))
	}
	err = pb_results.RegisterResultsServiceHandlerFromEndpoint(context.Background(), mux, ":"+fmt.Sprint(50054), []grpc.DialOption{grpc.WithInsecure()})
	if err != nil {
		logger.Fatal("failed to start gateway", zap.Error(err))
	}
	handler := LoggingMiddleware(logger)(mux)
	httpserver := http.Server{
		Addr:    ":" + fmt.Sprint(http_port),
		Handler: handler,
	}
	logger.Info("HTTP gateway is running on port " + fmt.Sprint(http_port) + "...")
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := httpserver.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("failed to serve:", zap.Error(err))
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	logger.Info("Shutdown signal received, starting graceful shutdown on HTTP gateway...")
	defer cancel()

	if err := httpserver.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown error", zap.Error(err))
	}
	wg.Wait()

	logger.Info("All Servers Stopped")
}

func LoggingMiddleware(logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			sw := &statusWriter{
				ResponseWriter: w,
				status:         default_status,
			}

			next.ServeHTTP(sw, r)
			logger.Info("HTTP Gateway Request",
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
				zap.String("query", r.URL.RawQuery),
				zap.Int("status", sw.status),
				zap.String("remote_addr", r.RemoteAddr),
				zap.String("user_agent", r.UserAgent()),
				zap.String("referer", r.Referer()),
				zap.Int64("content_length", r.ContentLength),
			)
		})
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}
