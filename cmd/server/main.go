package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/freitaseric/aresta/internal/web"
)

func main() {
	logger := slog.New(
		slog.NewTextHandler(
			os.Stdout,
			nil,
		),
	)

	router := web.NewRouter()

	server := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Info("aresta server started", "address", server.Addr)

	err := server.ListenAndServe()

	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server stopped unexpectedly", "error", err)
		os.Exit(1)
	}
}
