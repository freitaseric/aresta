package handlers

import (
	"net/http"

	"github.com/freitaseric/aresta/ui/pages"
)

func Home(w http.ResponseWriter, r *http.Request) {
	component := pages.Home()

	if err := component.Render(
		r.Context(),
		w,
	); err != nil {
		http.Error(w, "failed to render page", http.StatusInternalServerError)
	}
}
