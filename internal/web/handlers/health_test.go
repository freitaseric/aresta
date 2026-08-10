package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/freitaseric/aresta/internal/web/handlers"
)

func TestHealth(t *testing.T) {

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/health",
		nil,
	)

	recorder := httptest.NewRecorder()

	handlers.Health(recorder, request)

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
