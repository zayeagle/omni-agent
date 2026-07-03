package tui

import (
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

// scrollExtras bundles transient lines rendered inside the main scroll viewport.
type scrollExtras struct {
	prefix []string
	suffix []string
}

func (m *model) scrollExtras() scrollExtras {
	if m.confirming || m.checkpointing || m.planConfirming {
		return scrollExtras{}
	}
	w := m.layoutWidth()
	var ex scrollExtras
	t := m.currentTurn()
	if t != nil {
		if len(t.Tasks) > 0 {
			ex.suffix = append(ex.suffix, components.TaskPanelLines(t, w, m.workingLabel(), m.spinnerFrame)...)
		}
		if lines := components.CompletionLogLines(t); len(lines) > 0 {
			ex.suffix = append(ex.suffix, lines...)
		}
	}
	if m.isWorking() {
		ex.suffix = append(ex.suffix,
			components.WorkingIndicator(m.spinnerFrame, m.workingLabel(), w),
		)
	}
	return ex
}

func (m *model) completionPanel() components.CompletionPanel {
	if m.confirming || m.checkpointing || m.planConfirming {
		return components.CompletionPanel{}
	}
	t := m.currentTurn()
	if t == nil || !t.ShouldShowCompletionPanel() {
		return components.CompletionPanel{}
	}
	return components.CompletionPanelLayout(t, m.layoutWidth())
}

func (m *model) completionPanelLineCount() int {
	return 0 // completion panel lives inside the scroll viewport
}

func (m *model) scrollViewportHeight() int {
	return m.contentViewportHeight()
}

func (m *model) scrollPrefix() []string { return m.scrollExtras().prefix }
func (m *model) scrollSuffix() []string {
	return m.scrollExtras().suffix
}

func (m *model) scrollUp(lines int) {
	ex := m.scrollExtras()
	vh := m.scrollViewportHeight()
	m.turns.ScrollUp(lines, vh, ex.prefix, ex.suffix)
}

func (m *model) scrollDown(lines int) {
	ex := m.scrollExtras()
	vh := m.scrollViewportHeight()
	m.turns.ScrollDown(lines, vh, ex.prefix, ex.suffix)
}

func (m *model) scrollHint() string {
	ex := m.scrollExtras()
	return m.turns.ScrollHint(m.scrollViewportHeight(), ex.prefix, ex.suffix)
}
