package components

import (
	"strings"
	"testing"
)

func TestFooterLogPath_OnOwnLine(t *testing.T) {
	out := FooterLogPath(80, "/tmp/omnidev-agent.log")
	if out == "" {
		t.Fatal("expected log line")
	}
	if !strings.Contains(out, "log:") {
		t.Fatalf("missing log prefix: %q", out)
	}
}
