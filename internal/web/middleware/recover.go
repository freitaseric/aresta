package middleware

import (
	"log/slog"
	"net/http"

	"github.com/freitaseric/aresta/internal/apperror"
	"github.com/freitaseric/aresta/internal/web/response"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.ErrorContext(
					r.Context(),
					"panic recovered",
					"panic",
					recovered,
				)

				response.Error(
					w,
					r,
					apperror.Internal(
						"Erro interno do servidor.",
						nil,
					),
				)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
