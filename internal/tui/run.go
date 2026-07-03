package tui

import (
	"fmt"
	"os"

	"github.com/zayeagle/omnidev-agent/internal/agent"
	"github.com/zayeagle/omnidev-agent/internal/config"
	"github.com/zayeagle/omnidev-agent/internal/session"
)

// RunOptions wires dependencies for either TUI backend.
type RunOptions struct {
	Agent        *agent.Agent
	Config       *config.Config
	Guard        *agent.ProjectAwarenessGuard
	SessionStore *session.Store
	Version      string
	BuildTime    string
}

// Run starts the interactive TUI using the configured backend. Ctrl+T hot-swaps
// drivers in-process after persisting session state.
func Run(opts RunOptions) error {
	backend := ResolveBackend(opts.Config)
	if ForceFullRepaint() {
		switch backend {
		case BackendBubbleTea:
			fmt.Fprintf(os.Stderr, "omnidev-agent: %s backend · WSL/IDE repaint hints active\n", BackendLabel(backend))
		default:
			fmt.Fprintf(os.Stderr, "omnidev-agent: %s backend · WSL/IDE single-frame renderer\n", BackendLabel(backend))
		}
	}

	for {
		setActiveBackend(backend)
		var err error
		switch backend {
		case BackendBubbleTea:
			err = runBubbleTea(opts)
		default:
			err = runTView(opts)
		}
		if target, ok := ConsumeBackendSwitch(); ok {
			backend = target
			fmt.Fprintf(os.Stderr, "omnidev-agent: switching TUI backend → %s (Ctrl+T)\n", BackendLabel(backend))
			continue
		}
		return err
	}
}
