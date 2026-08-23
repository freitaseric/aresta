package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/freitaseric/aresta/internal/apperror"
	"github.com/freitaseric/aresta/internal/web/requestid"
)

func TestErrorWritesStandardResponse(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/test", nil)
	req = req.WithContext(requestid.WithContext(req.Context(), "req-123"))
	recorder := httptest.NewRecorder()

	Error(
		recorder,
		req,
		apperror.Conflict(
			"agent_slug_already_exists",
			"An agent with this slug already exists.",
			map[string]string{"field": "slug"},
		),
	)

	if recorder.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, recorder.Code)
	}

	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected JSON content type, got %q", got)
	}

	var body ErrorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}

	if body.Error.Code != "agent_slug_already_exists" {
		t.Fatalf("unexpected code: %q", body.Error.Code)
	}

	if body.Error.RequestID != "req-123" {
		t.Fatalf("unexpected request ID: %q", body.Error.RequestID)
	}
}

func TestErrorHidesUnknownCause(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/test", nil)
	recorder := httptest.NewRecorder()

	Error(
		recorder,
		req,
		errors.New("secret database details"),
	)

	var body ErrorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}

	if body.Error.Code != "internal_error" {
		t.Fatalf("unexpected code: %q", body.Error.Code)
	}

	if body.Error.Message == "secret database details" {
		t.Fatal("expected internal cause to be hidden")
	}
}
