package server

import (
	"account/internal/auth"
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
	"sync"
	"syscall"
	"time"
)

type Server struct {
	cfg         config.Config
	logger      *slog.Logger
	wg          *sync.WaitGroup
	userHandler *user.Handler
	authHandler *auth.Handler
}

func NewServer(
	cfg config.Config,
	logger *slog.Logger,
	wg *sync.WaitGroup,
	userHandler *user.Handler,
	authHandler *auth.Handler,
) *Server {
	return &Server{
		cfg:         cfg,
		logger:      logger,
		wg:          wg,
		userHandler: userHandler,
		authHandler: authHandler,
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

		err := srv.Shutdown(ctx)
		if err != nil {
			shutdownErr <- err
			return
		}

		s.logger.Info("completing background tasks", "addr", srv.Addr)

		s.wg.Wait()

		s.logger.Info("the server has stopped")

		shutdownErr <- nil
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
