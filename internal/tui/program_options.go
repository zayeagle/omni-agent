package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// WindowSizeFilter returns a Bubble Tea filter that clamps over-reported terminal
// dimensions before they reach both the renderer and the model. Without this,
// integrated terminals (Cursor, WSL) can report a width larger than the visible
// area; the renderer then skips truncation while the terminal soft-wraps each
// line, doubling physical rows and clipping the fixed header from the top.
func WindowSizeFilter() func(tea.Model, tea.Msg) tea.Msg {
	return func(_ tea.Model, msg tea.Msg) tea.Msg {
		m, ok := msg.(tea.WindowSizeMsg)
		if !ok {
			return msg
		}
		w, h := clampTerminalSize(m.Width, m.Height)
		return tea.WindowSizeMsg{Width: w, Height: h}
	}
}

// syncWindowSizeCmd re-reads the real TTY size (used on startup and after layout drift).
func syncWindowSizeCmd() tea.Cmd {
	return func() tea.Msg {
		w, h, ok := queryTTYSize()
		if !ok {
			return nil
		}
		w, h = clampTerminalSize(w, h)
		return tea.WindowSizeMsg{Width: w, Height: h}
	}
}
