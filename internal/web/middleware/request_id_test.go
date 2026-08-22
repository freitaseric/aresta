package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/freitaseric/aresta/internal/web/requestid"
)

func TestRequestIDReusesIncomingID(t *testing.T) {
	handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := requestid.FromContext(r.Context()); got != "req-existing" {
			t.Errorf("expected context request ID %q, got %q", "req-existing", got)
		}
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", "req-existing")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, req)

	if got := recorder.Header().Get("X-Request-ID"); got != "req-existing" {
		t.Fatalf("expected response request ID %q, got %q", "req-existing", got)
	}
}

func TestRequestIDGeneratesIDWhenMissing(t *testing.T) {
	handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requestid.FromContext(r.Context()) == "" {
			t.Error("expected generated request ID in context")
		}
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, req)

	if got := recorder.Header().Get("X-Request-ID"); got == "" {
		t.Fatal("expected generated request ID in response")
	}
}
