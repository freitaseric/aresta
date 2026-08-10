package web

import (
	"net/http"

	"github.com/freitaseric/aresta/internal/database/db"
	"github.com/freitaseric/aresta/internal/web/handlers"
	"github.com/freitaseric/aresta/internal/web/static"
)

func NewRouter(queries *db.Queries) http.Handler {
	mux := http.NewServeMux()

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
		handlers.Health,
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

	return mux
}
