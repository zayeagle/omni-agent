//go:build unix

package tui

import (
	"os"

	"github.com/gdamore/tcell/v2"
)

// openTViewScreen returns a custom screen when OMNIDEV_TUI_TTY=stdio (WSL/IDE workaround).
// Default: let tview create the screen inside Run().
func openTViewScreen() (tcell.Screen, error) {
	if os.Getenv("OMNIDEV_TUI_TTY") != "stdio" {
		return nil, os.ErrInvalid
	}
	tty, err := tcell.NewStdIoTty()
	if err != nil {
		return nil, err
	}
	return tcell.NewTerminfoScreenFromTty(tty)
}
