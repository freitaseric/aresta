package response

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/freitaseric/aresta/internal/apperror"
	"github.com/freitaseric/aresta/internal/web/requestid"
)

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Details   any    `json:"details,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

func Error(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *apperror.Error

	if !errors.As(err, &appErr) {
		appErr = apperror.Internal(
			"Não foi possível processar a solicitação.",
			err,
		)
	}

	if appErr.Kind == apperror.KindInternal {
		slog.ErrorContext(
			r.Context(),
			"internal application error",
			"error",
			err,
		)
	}

	requestID := requestid.FromContext(r.Context())

	JSON(
		w,
		appErr.Status,
		ErrorResponse{
			Error: ErrorBody{
				Code:      appErr.Code,
				Message:   appErr.Message,
				Details:   appErr.Details,
				RequestID: requestID,
			},
		},
	)
}
