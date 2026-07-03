package tui

import tea "github.com/charmbracelet/bubbletea"

// reflowTerminalCmd is now a no-op. Previously it injected tea.ClearScreen on
// shell_exec results and TaskPlanMsg, but this caused visible flicker on every
// tool call. Bubble Tea's incremental renderer handles dirty regions correctly.
func (m *model) reflowTerminalCmd() tea.Cmd {
	return nil
}

// agentFollowUpCmd is now a no-op — no more forced ClearScreen on agent events.
func (m *model) agentFollowUpCmd(_ tea.Msg) tea.Cmd {
	return nil
}
