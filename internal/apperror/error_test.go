package apperror

import (
	"errors"
	"testing"
)

func TestConstructors(t *testing.T) {
	tests := []struct {
		name    string
		err     *Error
		kind    Kind
		code    string
		status  int
		details any
		cause   error
	}{
		{
			name:    "validation",
			err:     Validation("validation_failed", "invalid fields", map[string]string{"name": "required"}),
			kind:    KindValidation,
			code:    "validation_failed",
			status:  422,
			details: map[string]string{"name": "required"},
		},
		{
			name:   "conflict",
			err:    Conflict("agent_slug_already_exists", "slug already exists", nil),
			kind:   KindConflict,
			code:   "agent_slug_already_exists",
			status: 409,
		},
		{
			name:   "unavailable",
			err:    Unavailable("database_unavailable", "database unavailable", errors.New("connection refused")),
			kind:   KindUnavailable,
			code:   "database_unavailable",
			status: 503,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Kind != tt.kind {
				t.Fatalf("expected kind %q, got %q", tt.kind, tt.err.Kind)
			}

			if tt.err.Code != tt.code {
				t.Fatalf("expected code %q, got %q", tt.code, tt.err.Code)
			}

			if tt.err.Status != tt.status {
				t.Fatalf("expected status %d, got %d", tt.status, tt.err.Status)
			}

			if tt.err.Details == nil && tt.details != nil {
				t.Fatal("expected error details")
			}
		})
	}
}

func TestErrorUnwrapsCause(t *testing.T) {
	cause := errors.New("connection refused")
	err := Unavailable("database_unavailable", "database unavailable", cause)

	if !errors.Is(err, cause) {
		t.Fatal("expected cause to be unwrapable")
	}
}

func TestNewWithEmptyCode(t *testing.T) {
	if err := New("", 400, "bad request"); err != nil {
		t.Fatal("expected nil error for empty code")
	}
}
