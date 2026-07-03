package tui

import (
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

// buildTViewDialogContent renders permission/plan overlays for tview (no lipgloss [key] tags).
func (m *model) buildTViewDialogContent(w int, working bool) string {
	var b strings.Builder
	if working {
		b.WriteString(components.WorkingIndicatorPlain(m.spinnerFrame, m.workingLabel(), w))
		b.WriteString("\n")
	}
	switch {
	case m.confirming:
		b.WriteString(components.ConfirmDialogPlain(w, m.confirmLevel, m.confirmDescription, m.confirmPreview, m.confirmTimeout))
	case m.checkpointing:
		b.WriteString(components.CheckpointDialogPlain(w, m.checkpointPhase, m.checkpointDone, m.checkpointTotal))
	case m.planConfirming:
		taskCount := 0
		if t := m.currentTurn(); t != nil {
			taskCount = len(t.Tasks)
		}
		b.WriteString(components.PlanConfirmDialogPlain(w, taskCount))
	}
	return strings.TrimRight(b.String(), "\n")
}
