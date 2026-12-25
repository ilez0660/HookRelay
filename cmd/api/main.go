package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"hookrelay/internal/config"
	"hookrelay/internal/feature/hookrelay/repository"
	"hookrelay/internal/feature/hookrelay/service"
	httptransport "hookrelay/internal/feature/hookrelay/transport/http"
	"hookrelay/internal/worker"
)

func main() {
	cfg := config.Load()
	logger, _ := zap.NewProduction()
	defer logger.Sync()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	repo, err := repository.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Fatal("connect database", zap.Error(err))
	}
	defer repo.Close()
	if err = repo.Migrate(ctx); err != nil {
		logger.Fatal("migrate database", zap.Error(err))
	}
	svc := service.New(repo)
	api := httptransport.New(svc, logger, cfg.MaxBody)
	srv := &http.Server{Addr: cfg.Addr, Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second}
	pool := worker.New(repo, cfg.WorkerCount, cfg.PollInterval, cfg.HTTPTimeout, logger)
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		pool.Run(ctx)
	}()
	go func() {
		logger.Info("HTTP server started", zap.String("addr", cfg.Addr))
		if e := srv.ListenAndServe(); e != nil && !errors.Is(e, http.ErrServerClosed) {
			logger.Fatal("HTTP server", zap.Error(e))
		}
	}()
	<-ctx.Done()
	shutdown, c := context.WithTimeout(context.Background(), 10*time.Second)
	defer c()
	if err = srv.Shutdown(shutdown); err != nil {
		logger.Error("HTTP shutdown", zap.Error(err))
	}
	select {
	case <-workerDone:
	case <-shutdown.Done():
		logger.Warn("worker pool did not stop before shutdown deadline")
	}
	logger.Info("shutdown complete")
}
