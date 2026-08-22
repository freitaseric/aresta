package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/freitaseric/aresta/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

type HealthHandler struct {
	config config.Config
	pool   *pgxpool.Pool
}

type healthResponse struct {
	Status string `json:"status"`
}

func NewHealthHandler(config config.Config, pool *pgxpool.Pool) *HealthHandler {
	return &HealthHandler{config: config, pool: pool}
}

func (h *HealthHandler) Index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := healthResponse{
		Status: "ok",
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "failed to enconde response", http.StatusInternalServerError)
	}
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if h.pool == nil {
		http.Error(w, "database pool is unavailable", http.StatusServiceUnavailable)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.config.Database.ConnectTimeout)
	defer cancel()

	if err := h.pool.Ping(ctx); err != nil {
		http.Error(w, "database is unavailable", http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(healthResponse{Status: "ok"})
}
