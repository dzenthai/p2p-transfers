package main

import (
	"account/internal/config"
	"account/internal/server"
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

	srv := server.NewServer(cfg, logger)

	return srv.Serve()
}
