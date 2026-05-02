package app

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"usflow/services/api/internal/auth"
	"usflow/services/api/internal/config"
	pgrepo "usflow/services/api/internal/repository/postgres"
	httptransport "usflow/services/api/internal/transport/http"
	"usflow/services/api/internal/usecase"
)

type App struct {
	cfg  config.Config
	pool *pgxpool.Pool
	http http.Handler
}

func New(cfg config.Config) (*App, error) {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.New: %w", err)
	}

	jwtSvc := auth.NewJWT(auth.JWTConfig{
		Secret:   cfg.JWT.Secret,
		Issuer:   "usflow",
		Audience: "usflow",
		TTL:      cfg.JWT.TTL,
	})

	repos := pgrepo.New(pool)

	ucs := usecase.New(usecase.Deps{
		Repos:          repos,
		JWT:            jwtSvc,
		DevAuthEnabled: cfg.DevAuthEnabled,
		TelegramToken:  cfg.TelegramBotToken,
	})

	router := httptransport.NewRouter(httptransport.Deps{
		Config:  cfg,
		Usecase: ucs,
		JWT:     jwtSvc,
	})

	return &App{cfg: cfg, pool: pool, http: router}, nil
}

func (a *App) HTTPHandler() http.Handler { return a.http }
