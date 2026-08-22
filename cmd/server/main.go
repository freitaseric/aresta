package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/freitaseric/aresta/internal/config"
	"github.com/freitaseric/aresta/internal/database"
	"github.com/freitaseric/aresta/internal/database/db"
	"github.com/freitaseric/aresta/internal/web"
)

func main() {
	if err := run(); err != nil {
		slog.Error(
			"application stopped",
			"error",
			err,
		)

		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := slog.New(
		slog.NewTextHandler(
			os.Stdout,
			nil,
		),
	)

	slog.SetDefault(logger)

	pool, err := database.Open(
		context.Background(),
		cfg.Database.URL,
		cfg.Database.ConnectTimeout,
	)
	if err != nil {
		return err
	}

	defer pool.Close()

	queries := db.New(pool)

	router := web.NewRouter(cfg, pool, queries)

	server := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           router,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer stop()

	serverErrors := make(
		chan error,
		1,
	)

	go func() {
		logger.Info("aresta server started.", "address", cfg.HTTP.Addr, "environment", cfg.Environment)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutdown signal received")

	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}

		return nil
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		cfg.HTTP.ShutdownTimeout,
	)
	defer cancel()

	logger.Info(
		"shutting down server",
		"timeout",
		cfg.HTTP.ShutdownTimeout,
	)

	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}

	return nil
}
