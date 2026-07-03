package tui

import (
	"os"
	"strings"
	"sync"

	"github.com/zayeagle/omnidev-agent/internal/config"
)

// Backend identifies which terminal UI driver to use.
type Backend string

const (
	BackendTView     Backend = "tview"
	BackendBubbleTea Backend = "bubbletea"

	envBackend = "OMNIDEV_TUI_BACKEND"
)

var (
	switchMu      sync.Mutex
	switchPending bool
	switchTarget  Backend
	activeBackend Backend
)

// DefaultBackend is tview (stable multi-platform layout).
func DefaultBackend() Backend { return BackendTView }

// ParseBackend maps config/env strings to a driver (unknown → default tview).
func ParseBackend(v string) Backend {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "bubble", "bubbletea", "bt", "tea":
		return BackendBubbleTea
	case "tview", "tv":
		return BackendTView
	default:
		return DefaultBackend()
	}
}

// ResolveBackend picks the TUI driver: env OMNIDEV_TUI_BACKEND, then cfg.tui_backend, else tview.
func ResolveBackend(cfg *config.Config) Backend {
	if v := strings.TrimSpace(os.Getenv(envBackend)); v != "" {
		return ParseBackend(v)
	}
	if cfg != nil {
		if v := strings.TrimSpace(cfg.TUIBackend); v != "" {
			return ParseBackend(v)
		}
	}
	return DefaultBackend()
}

// ActiveBackend reports the driver running in this process (for switch toggles).
func ActiveBackend() Backend {
	switchMu.Lock()
	defer switchMu.Unlock()
	if activeBackend != "" {
		return activeBackend
	}
	if v := strings.TrimSpace(os.Getenv(envBackend)); v != "" {
		return ParseBackend(v)
	}
	return DefaultBackend()
}

func setActiveBackend(b Backend) {
	switchMu.Lock()
	activeBackend = b
	switchMu.Unlock()
}

// RequestBackendSwitch schedules a hot-swap to another driver after persist.
func RequestBackendSwitch(to Backend) {
	switchMu.Lock()
	switchPending = true
	switchTarget = to
	switchMu.Unlock()
}

// ToggleBackend returns the other driver.
func ToggleBackend(current Backend) Backend {
	if current == BackendBubbleTea {
		return BackendTView
	}
	return BackendBubbleTea
}

// ConsumeBackendSwitch reports whether the run loop should restart with another driver.
func ConsumeBackendSwitch() (Backend, bool) {
	switchMu.Lock()
	defer switchMu.Unlock()
	if !switchPending {
		return "", false
	}
	switchPending = false
	return switchTarget, true
}

// BackendLabel is a short name for footer hints.
func BackendLabel(b Backend) string {
	switch b {
	case BackendBubbleTea:
		return "bubbletea"
	default:
		return "tview"
	}
}
