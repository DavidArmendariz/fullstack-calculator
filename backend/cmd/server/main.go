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
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"fullstack-calculator/backend/internal/calculator"
	"fullstack-calculator/backend/internal/httpapi"
)

const shutdownTimeout = 10 * time.Second

type config struct {
	addr      string
	staticDir string
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, logger, os.Getenv); err != nil {
		logger.Error("server stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{addr: ":8080", staticDir: getenv("STATIC_DIR")}
	if port := getenv("PORT"); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return config{}, fmt.Errorf("PORT must be a number between 1 and 65535, got %q", port)
		}
		cfg.addr = ":" + port
	}
	if cfg.staticDir != "" {
		index := filepath.Join(cfg.staticDir, "index.html")
		if info, err := os.Stat(index); err != nil || info.IsDir() {
			return config{}, fmt.Errorf("STATIC_DIR %q does not contain index.html", cfg.staticDir)
		}
	}
	return cfg, nil
}

func newServer(cfg config, logger *slog.Logger) *http.Server {
	handler := httpapi.NewHandler(httpapi.Config{
		Calculator: calculator.New(calculator.DefaultLimits),
		Logger:     logger,
		StaticDir:  cfg.staticDir,
	})
	return &http.Server{
		Addr:              cfg.addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}
}

func run(ctx context.Context, logger *slog.Logger, getenv func(string) string) error {
	cfg, err := loadConfig(getenv)
	if err != nil {
		return err
	}
	srv := newServer(cfg, logger)
	listener, err := net.Listen("tcp", cfg.addr)
	if err != nil {
		return err
	}
	return serve(ctx, srv, listener, logger)
}

func serve(ctx context.Context, srv *http.Server, listener net.Listener, logger *slog.Logger) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(listener)
	}()
	logger.Info("server started", slog.String("addr", listener.Addr().String()))

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown failed: %w", err)
	}
	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	logger.Info("server stopped cleanly")
	return nil
}
