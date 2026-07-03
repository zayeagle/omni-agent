package tui

import (
	"os"

	"github.com/gdamore/tcell/v2"
)

// ensureTermEnv fixes missing/dumb TERM before tcell terminfo lookup (common in CI/WSL misconfig).
func ensureTermEnv() {
	switch os.Getenv("TERM") {
	case "", "dumb", "unknown":
		_ = os.Setenv("TERM", "xterm-256color")
	}
}

// needsStdioTTY reports terminals where tcell's default /dev/tty binding is
// unreliable (WSL, Cursor/VS Code integrated terminal, Windows Terminal).
func needsStdioTTY() bool {
	return inWSL() || inIntegratedTerminal()
}

// openTViewScreen returns a custom screen when OMNIDEV_TUI_TTY=stdio (optional WSL workaround).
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

// seedTerminalSize reads the real TTY size before the first draw (WSL/conpty safe).
func seedTerminalSize() (int, int) {
	var candidatesW, candidatesH []int
	if w, h, ok := queryTTYSize(); ok {
		candidatesW = append(candidatesW, w)
		candidatesH = append(candidatesH, h)
	}
	if w, h, ok := querySttySize(); ok {
		candidatesW = append(candidatesW, w)
		candidatesH = append(candidatesH, h)
	}
	ew, eh := terminalSizeFromEnv()
	if ew >= 20 {
		candidatesW = append(candidatesW, ew)
	}
	if eh >= 10 {
		candidatesH = append(candidatesH, eh)
	}
	w := minPositive(candidatesW...)
	h := minPositive(candidatesH...)
	if w < 20 {
		w = 80
	}
	if h < 10 {
		h = 24
	}
	return w, h
}

// clampTViewTerminalSize corrects over-reported dimensions from WSL/conpty.
func clampTViewTerminalSize(reportedW, reportedH int) (int, int) {
	w, h := reportedW, reportedH
	if w < 20 {
		w = 80
	}
	if h < 10 {
		h = 24
	}
	if !needsStdioTTY() {
		return w, h
	}

	candidatesW := []int{w}
	candidatesH := []int{h}
	if tw, th, ok := queryTTYSize(); ok {
		candidatesW = append(candidatesW, tw)
		candidatesH = append(candidatesH, th)
	}
	if sw, sh, ok := querySttySize(); ok {
		candidatesW = append(candidatesW, sw)
		candidatesH = append(candidatesH, sh)
	}
	if cw := minPositive(candidatesW...); cw > 0 {
		w = cw
	}
	if ch := minPositive(candidatesH...); ch > 0 {
		h = ch
	}
	if w < 20 {
		w = 80
	}
	if h < 10 {
		h = 24
	}
	return w, h
}
