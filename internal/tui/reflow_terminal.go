package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/zayeagle/omnidev-agent/internal/agent"
)

const reflowDebounce = 400 * time.Millisecond

// reflowTerminalCmd requests a full repaint without re-entering alt-screen.
// Re-entering alt-screen mid-run breaks Cursor/Windows Terminal (scrollback
// append mode: each keystroke becomes a new "→ …" line).
func (m *model) reflowTerminalCmd() tea.Cmd {
	if time.Since(m.lastReflow) < reflowDebounce {
		return nil
	}
	m.lastReflow = time.Now()
	return tea.ClearScreen
}

// agentFollowUpCmd schedules a safe repaint after disruptive agent events.
func (m *model) agentFollowUpCmd(msg tea.Msg) tea.Cmd {
	switch msg.(type) {
	case agent.ToolResultMsg:
		if m.lastToolName == "shell_exec" {
			return m.reflowTerminalCmd()
		}
	case agent.TaskPlanMsg:
		return m.reflowTerminalCmd()
	default:
	}
	return nil
}
