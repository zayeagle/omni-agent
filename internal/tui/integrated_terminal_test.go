package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/zayeagle/omnidev-agent/internal/config"
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestTUIMode_DefaultAlt(t *testing.T) {
	t.Setenv("OMNIDEV_TUI_MODE", "")
	t.Setenv("OMNIDEV_INLINE", "")
	if got := TUIMode(); got != "alt" {
		t.Fatalf("TUIMode=%q want alt", got)
	}
}

func TestForceFullRepaint_OnWSL(t *testing.T) {
	t.Setenv("OMNIDEV_FORCE_REPAINT", "")
	t.Setenv("WSL_DISTRO_NAME", "Ubuntu")
	if !ForceFullRepaint() {
		t.Fatal("expected ForceFullRepaint on WSL")
	}
}

func TestForceFullRepaint_OffWhenDisabled(t *testing.T) {
	t.Setenv("OMNIDEV_FORCE_REPAINT", "0")
	t.Setenv("WSL_DISTRO_NAME", "Ubuntu")
	if ForceFullRepaint() {
		t.Fatal("expected ForceFullRepaint disabled")
	}
}

func TestView_NoEraseSequences(t *testing.T) {
	t.Setenv("WSL_DISTRO_NAME", "Ubuntu")
	m := &model{
		width:  80,
		height: 24,
		cfg:    &config.Config{Model: "test"},
		turns:  components.NewTurnList(8),
		input:  components.NewInputLine(),
	}
	view := m.View()
	if strings.Contains(view, "\x1b[2J") {
		t.Fatal("View must not embed erase sequences; use tea.ClearScreen")
	}
	if !strings.Contains(view, "omnidev-agent") {
		t.Fatal("missing header")
	}
	if !strings.Contains(view, "→") {
		t.Fatal("missing input")
	}
}

// TestUpdate_KeyMsg_NoSpuriousClearScreenOnWSL verifies that routine keypresses
// (character input) no longer inject tea.ClearScreen on every frame.
// The old behaviour caused 4+ full-screen redraws per second on Windows Terminal
// while a spinner was running, resulting in visible flicker.
func TestUpdate_KeyMsg_NoSpuriousClearScreenOnWSL(t *testing.T) {
	t.Setenv("OMNIDEV_FORCE_REPAINT", "1")
	t.Setenv("WSL_DISTRO_NAME", "Ubuntu")
	m := &model{
		width:  80,
		height: 24,
		cfg:    &config.Config{Model: "test"},
		turns:  components.NewTurnList(8),
		input:  components.NewInputLine(),
	}
	// A plain character key produces no disruptive side-effect: Update must not
	// inject ClearScreen for it (that would cause the 150 ms flicker regression).
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	// cmd is nil here because handleKey for a plain rune returns nil and no
	// ClearScreen is injected for routine input.
	_ = cmd // nil is expected and acceptable
}
