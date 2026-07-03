package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// WindowSizeFilter is a no-op passthrough. We trust Bubble Tea's reported
// terminal size directly — no more per-message syscalls.
func WindowSizeFilter() func(tea.Model, tea.Msg) tea.Msg {
	return func(_ tea.Model, msg tea.Msg) tea.Msg {
		return msg
	}
}

// syncWindowSizeCmd re-reads the real TTY size (startup + periodic fallback for
// terminals that miss SIGWINCH). Called infrequently (every 5 s).
func syncWindowSizeCmd() tea.Cmd {
	return func() tea.Msg {
		w, h, ok := queryTTYSize()
		if !ok {
			return nil
		}
		if w < 20 {
			w = 80
		}
		if h < 10 {
			h = 24
		}
		return tea.WindowSizeMsg{Width: w, Height: h}
	}
}
