package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"scale_models_hub/pkg/logger"
	"syscall"
	"time"
)

type Config struct {
	Addr         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	ShutdownTTL  time.Duration
}

type Server struct {
	http *http.Server
	log  *logger.Logger
	cfg  Config
}

func NewServer(handler http.Handler, cfg Config, log *logger.Logger) *Server {
	if cfg.ShutdownTTL <= 0 {
		cfg.ShutdownTTL = 15 * time.Second
	}
	return &Server{
		http: &http.Server{
			Addr:         cfg.Addr,
			Handler:      handler,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
		},
		log: log,
		cfg: cfg,
	}
}

func (s *Server) Run() error {
	errCh := make(chan error, 1)
	go func() {
		s.log.Info("http server starting", "component", "http", "addr", s.http.Addr)
		if err := s.http.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return fmt.Errorf("http server: %w", err)
	case sig := <-sigCh:
		s.log.Info("shutdown signal received", "component", "main", "signal", sig.String())
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.cfg.ShutdownTTL)
	defer cancel()

	if err := s.http.Shutdown(ctx); err != nil {
		s.log.Error("graceful shutdown failed", "component", "main", "err", err)
		_ = s.http.Close()
		return fmt.Errorf("shutdown: %w", err)
	}
	s.log.Info("server stopped gracefully", "component", "main")
	return nil
}
