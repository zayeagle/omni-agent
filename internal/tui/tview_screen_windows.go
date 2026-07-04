//go:build windows

package tui

import (
	"os"

	"github.com/gdamore/tcell/v2"
)

// openTViewScreen on Windows uses tview's default screen (NewStdIoTty is Unix-only).
func openTViewScreen() (tcell.Screen, error) {
	return nil, os.ErrInvalid
}
