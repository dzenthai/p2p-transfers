package main

import (
	"account/internal/auth"
	"account/internal/config"
	"account/internal/mailer"
	"account/internal/postgres"
	"account/internal/server"
	"account/internal/token"
	"account/internal/user"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"sync"
)

func main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	var wg sync.WaitGroup

	db, err := postgres.OpenDB(cfg.DB)
	if err != nil {
		return err
	}
	defer func(db *sql.DB) {
		_ = db.Close()
	}(db)

	mlr := mailer.New(cfg, logger)

	tokenStore := token.NewStore(db)

	userStore := user.NewStore(db)

	userHandler := user.NewHandler(logger, &wg, mlr, userStore, tokenStore)

	authHandler := auth.NewHandler(logger, cfg, userStore, tokenStore)

	srv := server.NewServer(cfg, logger, &wg, userHandler, authHandler)

	return srv.Serve()
}
