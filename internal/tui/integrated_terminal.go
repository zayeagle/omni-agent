package tui

import (
	"os"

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

// ForceFullRepaint reports WSL / IDE terminals that need tea.ClearScreen every
// frame. Without this, Bubble Tea's incremental renderer appends input lines
// ("→ ji", "→ jij"…) instead of redrawing header and footer.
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

func withForcedRepaint(m tea.Model, cmd tea.Cmd) (tea.Model, tea.Cmd) {
	if !ForceFullRepaint() {
		return m, cmd
	}
	if cmd == nil {
		return m, tea.ClearScreen
	}
	return m, tea.Batch(tea.ClearScreen, cmd)
}
