package tui

import (
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/config"
)

func TestResolveBackend_DefaultTView(t *testing.T) {
	t.Setenv(envBackend, "")
	if got := ResolveBackend(nil); got != BackendTView {
		t.Fatalf("ResolveBackend(nil)=%q want tview", got)
	}
}

func TestResolveBackend_EnvBubbleTea(t *testing.T) {
	t.Setenv(envBackend, "bubbletea")
	if got := ResolveBackend(nil); got != BackendBubbleTea {
		t.Fatalf("ResolveBackend()=%q want bubbletea", got)
	}
}

func TestResolveBackend_ConfigBubbleTea(t *testing.T) {
	t.Setenv(envBackend, "")
	cfg := &config.Config{TUIBackend: "bubble"}
	if got := ResolveBackend(cfg); got != BackendBubbleTea {
		t.Fatalf("ResolveBackend(cfg)=%q want bubbletea", got)
	}
}

func TestResolveBackend_EnvOverridesConfig(t *testing.T) {
	t.Setenv(envBackend, "tview")
	cfg := &config.Config{TUIBackend: "bubbletea"}
	if got := ResolveBackend(cfg); got != BackendTView {
		t.Fatalf("env should override config: got %q", got)
	}
}

func TestParseBackend_Aliases(t *testing.T) {
	cases := map[string]Backend{
		"tv":         BackendTView,
		"bubble":     BackendBubbleTea,
		"bt":         BackendBubbleTea,
		"unknown":    BackendTView,
		"":           BackendTView,
	}
	for in, want := range cases {
		if got := ParseBackend(in); got != want {
			t.Fatalf("ParseBackend(%q)=%q want %q", in, got, want)
		}
	}
}

func TestToggleBackend(t *testing.T) {
	if ToggleBackend(BackendTView) != BackendBubbleTea {
		t.Fatal("toggle from tview")
	}
	if ToggleBackend(BackendBubbleTea) != BackendTView {
		t.Fatal("toggle from bubbletea")
	}
}

func TestBackendSwitchQueue(t *testing.T) {
	RequestBackendSwitch(BackendBubbleTea)
	if b, ok := ConsumeBackendSwitch(); !ok || b != BackendBubbleTea {
		t.Fatalf("consume switch = %q %v", b, ok)
	}
	if _, ok := ConsumeBackendSwitch(); ok {
		t.Fatal("second consume should be false")
	}
}
