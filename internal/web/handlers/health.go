package handlers

import (
	"context"
	"net/http"

	"github.com/freitaseric/aresta/internal/apperror"
	"github.com/freitaseric/aresta/internal/config"
	"github.com/freitaseric/aresta/internal/web/response"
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
	response.JSON(
		w,
		http.StatusOK,
		healthResponse{Status: "ok"},
	)
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if h.pool == nil {
		response.Error(
			w,
			r,
			apperror.Unavailable(
				"database_unavailable",
				"banco de dados indisponível.",
				nil,
			),
		)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.config.Database.ConnectTimeout)
	defer cancel()

	if err := h.pool.Ping(ctx); err != nil {
		response.Error(
			w,
			r,
			apperror.Unavailable(
				"database_unavailable",
				"banco de dados indisponível.",
				nil,
			),
		)
		return
	}

	response.JSON(
		w,
		http.StatusOK,
		healthResponse{Status: "ok"},
	)
}
