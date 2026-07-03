package llm

import (
	"context"
	"testing"
	"time"
)

func TestHTTPClientForContext_UsesRemainingDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()

	client := httpClientForContext(ctx, 120)
	if client.Timeout < 7*time.Minute {
		t.Fatalf("expected HTTP timeout near 8m budget, got %s", client.Timeout)
	}
}

func TestHTTPClientForContext_ConfigWhenNoDeadline(t *testing.T) {
	client := httpClientForContext(context.Background(), 90)
	if client.Timeout != 90*time.Second {
		t.Fatalf("expected 90s, got %s", client.Timeout)
	}
}

func TestHTTPClientForContext_UnlimitedWhenNoDeadlineAndZeroConfig(t *testing.T) {
	client := httpClientForContext(context.Background(), 0)
	if client.Timeout != 0 {
		t.Fatalf("expected unlimited, got %s", client.Timeout)
	}
}
