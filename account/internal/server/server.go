package server

import (
	"account/internal/config"
	"account/internal/user"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Server struct {
	cfg         config.Config
	logger      *slog.Logger
	userHandler *user.Handler
}

func NewServer(
	cfg config.Config,
	logger *slog.Logger,
	userHandler *user.Handler,
) *Server {
	return &Server{
		cfg:         cfg,
		logger:      logger,
		userHandler: userHandler,
	}
}

func (s *Server) Serve() error {
	srv := http.Server{
		Addr:              fmt.Sprintf(":%d", s.cfg.AppPort),
		Handler:           s.routes(),
		ReadTimeout:       5 * time.Minute,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       time.Minute,
		ErrorLog:          slog.NewLogLogger(slog.NewTextHandler(os.Stderr, nil), slog.LevelError),
	}

	shutdownErr := make(chan error, 1)
	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		sig := <-ch

		s.logger.Info("shutting down the server", "signal", sig)

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		s.logger.Info("completing background tasks", "addr", srv.Addr)

		err := srv.Shutdown(ctx)

		s.logger.Info("the server has stopped")

		shutdownErr <- err
	}()

	l, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}

	s.logger.Info("starting server", "addr", l.Addr(), "env", s.cfg.AppEnv)

	err = srv.Serve(l)
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return <-shutdownErr
}
