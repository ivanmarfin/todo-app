package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/ivanmarfin/todo-app/backend/internal/auth"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/caarlos0/env/v11"
	"github.com/ivanmarfin/todo-app/backend/internal/httpapi"
)

type config struct {
	Address     string `env:"API_ADDRESS" envDefault:":8080"`
	Migrate     bool   `env:"MIGRATE_ON_START"`
	DatabaseURL string `env:"DATABASE_URL"`
	Secret      string `env:"JWT_SECRET,required,notEmpty"`
	Origin      string `env:"APP_ORIGIN,required,notEmpty"`
}

func loadConfig() (*config, error) {
	cfg, err := env.ParseAs[config]()
	if err != nil {
		return nil, err
	}
	if len(cfg.Secret) < 32 {
		return nil, errors.New("JWT_SECRET must contain at least 32 bytes")
	}
	u, err := url.Parse(cfg.Origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") ||
		u.Hostname() == "" || cfg.Origin != u.Scheme+"://"+u.Host {
		return nil, errors.New("APP_ORIGIN must be an HTTP(S) origin")
	}
	return &cfg, nil
}

func newServer(ctx context.Context) (*http.Server, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return nil, errors.New("invalid database configuration")
	}
	if cfg.Migrate {
		if goose.SetDialect("postgres") != nil || goose.UpContext(ctx, db, "migrations") != nil {
			return nil, errors.New("database migration failed")
		}
	}
	go auth.Cleanup(ctx, time.Hour, auth.ExpiredSessions(db))
	return &http.Server{Addr: cfg.Address, Handler: httpapi.NewRouter(cfg.Origin, db, []byte(cfg.Secret)), ReadHeaderTimeout: 5 * time.Second}, nil
}

func main() {
	srv, err := newServer(context.Background())
	if err != nil {
		slog.Error("Invalid server configuration", "error", err)
		os.Exit(1)
	}
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("HTTP server stopped", "error", err)
		os.Exit(1)
	}
}
