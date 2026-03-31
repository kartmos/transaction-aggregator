package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"transaction-aggregator/internal/auth"
	"transaction-aggregator/internal/config"
	handlerhttp "transaction-aggregator/internal/handler/http"
	"transaction-aggregator/internal/repository/postgres"
	"transaction-aggregator/internal/service"
	pgclient "transaction-aggregator/pkg/postgres"
)

func main() {
	cfg := config.MustLoad()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	jwtTTL, err := time.ParseDuration(cfg.JWT.TTL)
	if err != nil {
		logger.Error("invalid jwt ttl", "value", cfg.JWT.TTL, "error", err)
		os.Exit(1)
	}

	pg, err := pgclient.New(cfg.PG.DSN)
	if err != nil {
		logger.Error("postgres init failed", "error", err)
		os.Exit(1)
	}
	defer pg.Close()
	logger.Info("postgres connected")

	transactionRepo := postgres.NewTransactionRepository(pg.Pool())
	transactionService := service.NewTransactionService(transactionRepo)
	authManager := auth.NewManager(cfg.JWT.Secret, jwtTTL)
	transactionHandler := handlerhttp.NewTransactionHandler(transactionService, authManager)

	router := http.NewServeMux()
	transactionHandler.Register(router)
	handler := handlerhttp.LoggingMiddleware(logger.With("layer", "http_middleware"))(router)

	server := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       30 * time.Second,
		WriteTimeout:      10 * time.Second,
	}

	go func() {
		logger.Info("http server started", "addr", cfg.HTTP.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	logger.Info("shutdown signal received")

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("server shutdown failed", "error", err)
		return
	}

	logger.Info("http server stopped")
}
