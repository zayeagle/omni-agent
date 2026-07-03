package tui

import (
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func mouseMode() string {
	return os.Getenv("OMNIDEV_MOUSE")
}

func wheelMouseEnabled() bool {
	if os.Getenv("OMNIDEV_NO_MOUSE") == "1" {
		return false
	}
	switch mouseMode() {
	case "off", "0", "none":
		return false
	case "cell", "full", "1":
		return false // launcher uses tea.WithMouseCellMotion instead
	case "wheel", "scroll":
		return true
	default:
		// Off by default so the terminal can handle drag-to-select copy.
		// Enable with OMNIDEV_MOUSE=wheel or OMNIDEV_MOUSE_SCROLL=1.
		return os.Getenv("OMNIDEV_MOUSE_SCROLL") == "1"
	}
}

func cellMouseEnabled() bool {
	if os.Getenv("OMNIDEV_NO_MOUSE") == "1" {
		return false
	}
	switch mouseMode() {
	case "cell", "full", "1":
		return true
	default:
		return false
	}
}

// MouseProgramOptions returns bubbletea options for the configured mouse mode.
// Only explicit cell/full mode enables capture; wheel scroll uses keyboard/terminal defaults
// so alt-screen redraw stays stable while typing.
func MouseProgramOptions() []tea.ProgramOption {
	if cellMouseEnabled() {
		return []tea.ProgramOption{tea.WithMouseCellMotion()}
	}
	return nil
}