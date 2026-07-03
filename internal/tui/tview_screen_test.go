package tui

import (
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/config"
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestNeedsStdioTTY_WSL(t *testing.T) {
	t.Setenv("WSL_DISTRO_NAME", "Ubuntu")
	t.Setenv("WSLENV", "")
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("CURSOR_TRACE_ID", "")
	if !needsStdioTTY() {
		t.Fatal("expected stdio tty on WSL")
	}
}

func TestNeedsStdioTTY_CursorIDE(t *testing.T) {
	t.Setenv("WSL_DISTRO_NAME", "")
	t.Setenv("CURSOR_TRACE_ID", "trace-1")
	if !needsStdioTTY() {
		t.Fatal("expected stdio tty in Cursor integrated terminal")
	}
}

func TestClampTViewTerminalSize_MinBounds(t *testing.T) {
	w, h := clampTViewTerminalSize(5, 3)
	if w != 80 || h != 24 {
		t.Fatalf("expected min bounds 80x24, got %dx%d", w, h)
	}
}

func TestClampTViewTerminalSize_PassthroughNative(t *testing.T) {
	t.Setenv("WSL_DISTRO_NAME", "")
	t.Setenv("WSLENV", "")
	t.Setenv("CURSOR_TRACE_ID", "")
	t.Setenv("TERM_PROGRAM", "")
	w, h := clampTViewTerminalSize(120, 40)
	if w != 120 || h != 40 {
		t.Fatalf("expected passthrough 120x40, got %dx%d", w, h)
	}
}

func TestTViewIdleFrame_NotEmptyAtZeroSize(t *testing.T) {
	m := &model{
		width:  0,
		height: 0,
		cfg:    &config.Config{Model: "test-model"},
		turns:  components.NewTurnList(8),
		input:  components.NewInputLine(),
	}
	text := stripTViewTags(assembleTViewFrame(m))
	if strings.TrimSpace(text) == "" {
		t.Fatal("idle assembleTViewFrame should not be empty with zero cached size")
	}
	if !strings.Contains(text, "omnidev-agent") {
		t.Fatalf("expected header in idle frame:\n%s", text)
	}
	if !strings.Contains(text, "HEADER") {
		t.Fatal("expected header divider")
	}
}

func TestTViewBootstrapText_HasPrompt(t *testing.T) {
	text := stripTViewTags(tviewBootstrapText(80))
	if !strings.Contains(text, "message") {
		t.Fatalf("bootstrap missing prompt:\n%s", text)
	}
	if !strings.Contains(text, "INPUT") || !strings.Contains(text, "╭") {
		t.Fatal("bootstrap missing input box")
	}
}
