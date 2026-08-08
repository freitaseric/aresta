package web

import (
	"net/http"

	"github.com/freitaseric/aresta/internal/web/handlers"
	"github.com/freitaseric/aresta/internal/web/static"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()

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

	return mux
}
