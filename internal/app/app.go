package app

import (
	"net/http"
	"time"

	"transaction-aggregator/internal/auth"
	"transaction-aggregator/internal/config"
	handlerhttp "transaction-aggregator/internal/handler/http"
	"transaction-aggregator/internal/repository/postgres"
	"transaction-aggregator/internal/service"
	pgclient "transaction-aggregator/pkg/postgres"
)

type App struct {
	router *http.ServeMux
	pg     *pgclient.Client
}

func New(cfg config.Config) (*App, error) {
	pg, err := pgclient.New(cfg.PG.DSN)
	if err != nil {
		return nil, err
	}

	jwtTTL, err := time.ParseDuration(cfg.JWT.TTL)
	if err != nil {
		pg.Close()
		return nil, err
	}

	transactionRepo := postgres.NewTransactionRepository(pg.Pool())
	transactionService := service.NewTransactionService(transactionRepo)
	authManager := auth.NewManager(cfg.JWT.Secret, jwtTTL)
	transactionHandler := handlerhttp.NewTransactionHandler(transactionService, authManager)

	router := http.NewServeMux()
	transactionHandler.Register(router)

	return &App{
		router: router,
		pg:     pg,
	}, nil
}

func (a *App) Router() http.Handler {
	return a.router
}

func (a *App) Close() error {
	a.pg.Close()
	return nil
}
