// Package main starts the Go HTTP service.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"preflight-check/server/internal/db"
	"preflight-check/server/internal/router"
)

const (
	defaultPort       = "3000"
	portBits          = 16
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 15 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 60 * time.Second
	shutdownTimeout   = 10 * time.Second
	errorKey          = "error"
)

type config struct {
	port               string
	limitedDatabaseURL string
	apiToken           string
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, logger)
	stop()
	if err != nil {
		logger.ErrorContext(ctx, "server stopped", slog.Any(errorKey, err))
		os.Exit(1)
	}
}

func loadConfig() (config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}
	if number, err := strconv.ParseUint(port, 10, portBits); err != nil || number == 0 {
		return config{}, errors.New("PORT must be between 1 and 65535")
	}
	return config{
		port:               port,
		limitedDatabaseURL: os.Getenv("LIMITED_DATABASE_URL"),
		apiToken:           os.Getenv("PREFLIGHT_API_TOKEN"),
	}, nil
}

func run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	if cfg.apiToken == "" {
		logger.WarnContext(ctx, "PREFLIGHT_API_TOKEN is not set; protected routes are disabled")
	}

	_, handler := router.New(logger, cfg.apiToken)
	if cfg.limitedDatabaseURL != "" {
		pool, poolErr := db.NewPool(ctx, cfg.limitedDatabaseURL)
		if poolErr != nil {
			// A malformed database URL can expose credentials in the pgx error.
			return errors.New("cannot create database pool; check LIMITED_DATABASE_URL")
		}
		defer pool.Close()
	}

	server := &http.Server{
		Addr:              net.JoinHostPort("", cfg.port),
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
	return serve(ctx, server)
}

func serve(ctx context.Context, server *http.Server) error {
	served := make(chan error, 1)
	go func() {
		served <- server.ListenAndServe()
	}()

	select {
	case err := <-served:
		return fmt.Errorf("serve HTTP: %w", err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shut down HTTP: %w", err)
		}
		if err := <-served; !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
		return nil
	}
}
