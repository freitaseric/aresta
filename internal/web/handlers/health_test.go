package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/freitaseric/aresta/internal/config"
	"github.com/freitaseric/aresta/internal/web/handlers"
)

func TestHealth(t *testing.T) {
	healthHandler := handlers.NewHealthHandler(config.Config{}, nil)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/health",
		nil,
	)

	recorder := httptest.NewRecorder()

	healthHandler.Index(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			recorder.Code,
		)
	}

	var response struct {
		Status string `json:"status"`
	}

	err := json.NewDecoder(recorder.Body).Decode(&response)
	if err != nil {
		t.Fatal(err)
	}

	if response.Status != "ok" {
		t.Fatalf(
			"expected status ok, got %q",
			response.Status,
		)
	}
}

func TestHealthReadyWithoutDatabase(t *testing.T) {
	healthHandler := handlers.NewHealthHandler(config.Config{}, nil)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/health/ready",
		nil,
	)

	recorder := httptest.NewRecorder()

	healthHandler.Ready(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusServiceUnavailable,
			recorder.Code,
		)
	}

	var response struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}

	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}

	if response.Error.Code != "database_unavailable" {
		t.Fatalf(
			"expected error code %q, got %q",
			"database_unavailable",
			response.Error.Code,
		)
	}
}
