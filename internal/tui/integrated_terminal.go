package tui

import (
	"os"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// TUIMode returns "alt" (alternate screen) or "inline" (main buffer only).
// Default is alt; set OMNIDEV_TUI_MODE=inline to disable alt-screen.
func TUIMode() string {
	if os.Getenv("OMNIDEV_INLINE") == "1" {
		return "inline"
	}
	switch os.Getenv("OMNIDEV_TUI_MODE") {
	case "inline", "alt":
		return os.Getenv("OMNIDEV_TUI_MODE")
	}
	return "alt"
}

// ForceFullRepaint reports WSL / IDE terminals that need tea.ClearScreen on
// disruptive events (shell output, resize, dialog transitions). Spinner ticks
// no longer trigger ClearScreen — Bubble Tea's incremental diff handles those.
func ForceFullRepaint() bool {
	if os.Getenv("OMNIDEV_FORCE_REPAINT") == "0" {
		return false
	}
	return inIntegratedTerminal() || inWSL()
}

// AltScreenEnabled reports whether Bubble Tea should use the alternate screen buffer.
func AltScreenEnabled() bool {
	return TUIMode() == "alt"
}

// repaintLimiter gates ClearScreen injections to at most once per window so
// spinner ticks (250 ms) do not cause 4 full-screen redraws per second.
var repaintLimiter = struct {
	mu       sync.Mutex
	lastSent time.Time
}{} //nolint:exhaustruct

// repaintWindow is the minimum gap between consecutive ClearScreen commands.
// Shorter than the spinner interval (250 ms) so disruptive events feel instant.
const repaintWindow = 200 * time.Millisecond

// needsClearScreen returns true when ForceFullRepaint is active AND enough time
// has elapsed since the last ClearScreen. Call only for disruptive events (resize,
// shell tool result, dialog open/close) — never for routine spinner ticks.
func needsClearScreen() bool {
	if !ForceFullRepaint() {
		return false
	}
	repaintLimiter.mu.Lock()
	defer repaintLimiter.mu.Unlock()
	if time.Since(repaintLimiter.lastSent) < repaintWindow {
		return false
	}
	repaintLimiter.lastSent = time.Now()
	return true
}

// withForcedRepaint is a no-op passthrough. ClearScreen is now only injected
// explicitly by specific disruptive events (reflowTerminalCmd, resize, dialog
// transitions) rather than blanket-injecting on every Update() return.
// This eliminates the ~5 Hz full-screen flicker that occurred on Windows Terminal
// when agent messages arrived faster than the rate-limit window.
func withForcedRepaint(m tea.Model, cmd tea.Cmd) (tea.Model, tea.Cmd) {
	return m, cmd
}

// requestClearScreen returns tea.ClearScreen if ForceFullRepaint is active and
// enough time has elapsed since the last clear. Call explicitly from events that
// need a full redraw (shell_exec result, dialog open/close, window resize).
func requestClearScreen() tea.Cmd {
	if !needsClearScreen() {
		return nil
	}
	return tea.ClearScreen
}
