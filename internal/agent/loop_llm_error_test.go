package agent

import (
	"context"
	"strings"
	"testing"
)

func TestFormatLLMError_Deadline(t *testing.T) {
	msg := formatLLMError(context.DeadlineExceeded)
	if !strings.Contains(msg, "timed out") || !strings.Contains(msg, "sub_agent_timeout") {
		t.Fatalf("unexpected: %q", msg)
	}
}

func TestFormatLLMError_Other(t *testing.T) {
	msg := formatLLMError(context.Canceled)
	if !strings.HasPrefix(msg, "LLM error:") {
		t.Fatalf("unexpected: %q", msg)
	}
}
