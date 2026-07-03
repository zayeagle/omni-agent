package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// pumpCmd executes a Bubble Tea command and delivers resulting messages to post.
// Used by the tview driver to reuse the same Update/cmd graph as bubbletea.
func pumpCmd(cmd tea.Cmd, post func(tea.Msg)) {
	if cmd == nil {
		return
	}
	go func() {
		deliverCmdResult(cmd(), post)
	}()
}

func deliverCmdResult(msg tea.Msg, post func(tea.Msg)) {
	if msg == nil {
		return
	}
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			pumpCmd(c, post)
		}
		return
	}
	post(msg)
}
