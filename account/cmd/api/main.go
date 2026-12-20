package main

import (
	"account/internal/config"
	"account/internal/mailer"
	"account/internal/postgres"
	"account/internal/server"
	"account/internal/user"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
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

	db, err := postgres.OpenDB(cfg.DB)
	if err != nil {
		return err
	}
	defer func(db *sql.DB) {
		_ = db.Close()
	}(db)

	mlr := mailer.New(logger, cfg.MailerAPIKey, cfg.MailerSender)

	userStore := user.NewStore(db)

	userHandler := user.NewHandler(logger, mlr, userStore)

	srv := server.NewServer(cfg, logger, userHandler)

	return srv.Serve()
}
