package requestid

import (
	"context"
	"testing"
)

func TestContextRoundTrip(t *testing.T) {
	ctx := WithContext(context.Background(), "req-123")

	if got := FromContext(ctx); got != "req-123" {
		t.Fatalf("expected request ID %q, got %q", "req-123", got)
	}
}

func TestFromContextWithoutID(t *testing.T) {
	if got := FromContext(context.Background()); got != "" {
		t.Fatalf("expected empty request ID, got %q", got)
	}
}
