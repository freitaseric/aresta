package web

import (
	"net/http"

	"github.com/freitaseric/aresta/internal/config"
	"github.com/freitaseric/aresta/internal/database/db"
	"github.com/freitaseric/aresta/internal/web/handlers"
	"github.com/freitaseric/aresta/internal/web/middleware"
	"github.com/freitaseric/aresta/internal/web/static"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(config config.Config, pool *pgxpool.Pool, queries *db.Queries) http.Handler {
	mux := http.NewServeMux()

	healthHandler := handlers.NewHealthHandler(config, pool)
	agentsHandler := handlers.NewAgentsHandler(queries)

	// Static assets
	mux.Handle(
		"GET /static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(
				http.FS(static.Files),
			),
		),
	)

	mux.HandleFunc(
		"GET /",
		handlers.Home,
	)

	mux.HandleFunc(
		"GET /api/health",
		healthHandler.Index,
	)

	mux.HandleFunc(
		"GET /api/health/ready",
		healthHandler.Ready,
	)

	mux.HandleFunc(
		"GET /agents",
		agentsHandler.Index,
	)

	mux.HandleFunc(
		"GET /agents/new",
		agentsHandler.New,
	)

	mux.HandleFunc(
		"GET /agents/new/close",
		agentsHandler.CloseNew,
	)

	mux.HandleFunc(
		"POST /agents",
		agentsHandler.Create,
	)

	return middleware.RequestID(
		middleware.Recover(mux),
	)
}
