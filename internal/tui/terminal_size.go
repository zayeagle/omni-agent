package tui

import (
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/term"
)

// terminalSizeFromEnv reads COLUMNS/LINES when WindowSizeMsg has not arrived yet.
func terminalSizeFromEnv() (width, height int) {
	width, height = 80, 24
	if s := os.Getenv("COLUMNS"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			width = n
		}
	}
	if s := os.Getenv("LINES"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			height = n
		}
	}
	return width, height
}

func queryTTYSize() (width, height int, ok bool) {
	fd := os.Stdout.Fd()
	if !term.IsTerminal(fd) {
		return 0, 0, false
	}
	w, h, err := term.GetSize(fd)
	if err != nil || w < 1 || h < 1 {
		return 0, 0, false
	}
	return w, h, true
}

// querySttySize reads rows/cols via stty when GetSize matches an over-reported value.
func querySttySize() (width, height int, ok bool) {
	out, err := exec.Command("stty", "size").Output()
	if err != nil {
		return 0, 0, false
	}
	parts := strings.Fields(strings.TrimSpace(string(out)))
	if len(parts) != 2 {
		return 0, 0, false
	}
	h, err1 := strconv.Atoi(parts[0])
	w, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || w < 1 || h < 1 {
		return 0, 0, false
	}
	return w, h, true
}

func inIntegratedTerminal() bool {
	switch os.Getenv("TERM_PROGRAM") {
	case "vscode", "Tabby", "Hyper":
		return true
	}
	if os.Getenv("CURSOR_TRACE_ID") != "" ||
		os.Getenv("VSCODE_IPC_HOOK") != "" ||
		os.Getenv("CURSOR_AGENT") != "" ||
		os.Getenv("WT_SESSION") != "" {
		return true
	}
	return false
}

// inWSL reports Linux-on-WSL (Microsoft kernel / WSL env vars).
func inWSL() bool {
	if os.Getenv("WSL_DISTRO_NAME") != "" || os.Getenv("WSLENV") != "" {
		return true
	}
	return isWSLKernel()
}

func isWSLKernel() bool {
	b, err := os.ReadFile("/proc/sys/kernel/osrelease")
	return err == nil && strings.Contains(strings.ToLower(string(b)), "microsoft")
}

// integratedTerminalAdjust reserves rows for IDE tab/status chrome not included in reports.
func integratedTerminalAdjust(width, height int) (int, int) {
	if os.Getenv("OMNIDEV_NO_IDE_TERM_ADJUST") == "1" || !inIntegratedTerminal() {
		return width, height
	}
	// Respect explicit COLUMNS/LINES the user exported (e.g. tput cols/lines).
	if os.Getenv("LINES") == "" {
		if height > 14 {
			height -= 2
		} else if height > 10 {
			height--
		}
	}
	if width < 20 {
		width = 80
	}
	if height < 10 {
		height = 24
	}
	return width, height
}

func minPositive(vals ...int) int {
	best := 0
	for _, v := range vals {
		if v < 1 {
			continue
		}
		if best == 0 || v < best {
			best = v
		}
	}
	return best
}

// clampTerminalSize picks the smallest trustworthy width/height from Bubble Tea,
// TTY GetSize, stty, and COLUMNS/LINES so layout matches physical cells.
func clampTerminalSize(width, height int) (int, int) {
	envW, envH := terminalSizeFromEnv()
	tw, th, tok := queryTTYSize()
	sw, sh, sok := querySttySize()

	w := minPositive(width, envW)
	if tok {
		w = minPositive(w, tw)
	}
	if sok {
		w = minPositive(w, sw)
	}
	h := minPositive(height, envH)
	if tok {
		h = minPositive(h, th)
	}
	if sok {
		h = minPositive(h, sh)
	}
	if w < 1 {
		w = 80
	}
	if h < 1 {
		h = 24
	}
	return integratedTerminalAdjust(w, h)
}

// viewDimensions returns the width/height used for layout (model size with env fallback).
func (m *model) viewDimensions() (width, height int) {
	width, height = m.width, m.height
	if width < 1 || height < 1 {
		fallbackW, fallbackH := terminalSizeFromEnv()
		if width < 1 {
			width = fallbackW
		}
		if height < 1 {
			height = fallbackH
		}
	}
	return clampTerminalSize(width, height)
}

// layoutWidth is the display width used for wrapping and ANSI clipping.
func (m *model) layoutWidth() int {
	w, _ := m.viewDimensions()
	return effectiveWidth(w)
}

// effectiveHeight is the row budget for View(). Must match the clamped WindowSizeMsg
// height so Bubble Tea's renderer (which drops lines from the top when len(lines) > height)
// never clips the fixed header or chrome bands.
func (m *model) effectiveHeight() int {
	_, h := m.viewDimensions()
	if h < 10 {
		return 24
	}
	return h
}
