package middleware

import (
	"net/http"

	"github.com/freitaseric/aresta/internal/web/requestid"
	"github.com/google/uuid"
)

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")

		if id == "" {
			id = uuid.NewString()
		}

		ctx := requestid.WithContext(r.Context(), id)

		w.Header().Set("X-Request-ID", id)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
