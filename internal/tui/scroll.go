package tui

import (
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

// transcriptTodoGapLines inserts a light spacer between the transcript and To-dos panel.
// Terminals use full-height cells; one mostly-blank row reads as ~半行 visual separation.
func transcriptTodoGapLines(width int) []string {
	switch ActiveBackend() {
	case BackendTView:
		return []string{tviewTranscriptTodoGap(width)}
	default:
		return []string{""}
	}
}

func tviewTranscriptTodoGap(width int) string {
	if width < 1 {
		width = 80
	}
	// Mostly empty row — subtle separation without a heavy blank band.
	return clipTViewDisplayLine(tviewMarkdownLabel+" "+tviewColorReset(), width)
}

// scrollExtras bundles transient lines rendered inside the main scroll viewport.
type scrollExtras struct {
	prefix               []string
	suffix               []string // bubbletea: tasks + lipgloss completion + working
	suffixTasks          []string // tasks + working (pinned during execution)
	tviewCompletionBody  []string // scrollable: header + summary
	tviewCompletionPin   []string // pinned: files changed + project location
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
			ex.suffixTasks = append(ex.suffixTasks, transcriptTodoGapLines(w)...)
			ex.suffix = append(ex.suffix, transcriptTodoGapLines(w)...)
			taskLines := components.TaskPanelLines(t, w, m.workingLabel(), m.spinnerFrame)
			ex.suffixTasks = append(ex.suffixTasks, taskLines...)
			ex.suffix = append(ex.suffix, taskLines...)
		}
		if t.ShouldShowCompletionPanel() {
			if ActiveBackend() == BackendTView {
				body, pin := tviewCompletionSections(t, w)
				ex.tviewCompletionBody = body
				ex.tviewCompletionPin = pin
				ex.suffix = append(ex.suffix, body...)
				ex.suffix = append(ex.suffix, pin...)
			} else if lines := components.CompletionScrollLines(t, w); len(lines) > 0 {
				ex.suffix = append(ex.suffix, lines...)
			}
		}
	}
	if m.isWorking() {
		working := components.WorkingIndicator(m.spinnerFrame, m.workingLabel(), w)
		ex.suffixTasks = append(ex.suffixTasks, working)
		ex.suffix = append(ex.suffix, working)
	}
	return ex
}

func (m *model) scrollExtrasForNavigation(scrollH int) scrollExtras {
	ex := m.scrollExtras()
	if ActiveBackend() == BackendTView && m.tviewPinsTail(ex, scrollH) {
		return m.conversationScrollExtras(ex)
	}
	return ex
}

func (m *model) scrollViewportHeightForNavigation() int {
	if ActiveBackend() == BackendTView {
		layout := m.computeTViewBandLayout()
		ex := m.scrollExtras()
		if m.tviewPinsTail(ex, layout.scrollH) {
			return layout.scrollH - m.tviewPinnedTailDisplayRows(ex, layout.scrollH)
		}
		return layout.scrollH
	}
	return m.contentViewportHeight()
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
	if ActiveBackend() == BackendTView {
		return m.computeTViewBandLayout().scrollH
	}
	return m.contentViewportHeight()
}

func (m *model) scrollPrefix() []string { return m.scrollExtras().prefix }
func (m *model) scrollSuffix() []string {
	return m.scrollExtras().suffix
}

func (m *model) scrollUp(lines int) {
	if ActiveBackend() == BackendTView {
		layout := m.computeTViewBandLayout()
		ex := m.scrollExtrasForNavigation(layout.scrollH)
		m.turns.ScrollUp(lines, m.scrollViewportHeightForNavigation(), ex.prefix, m.tviewScrollSuffix(ex))
		return
	}
	ex := m.scrollExtras()
	m.turns.ScrollUp(lines, m.scrollViewportHeight(), ex.prefix, ex.suffix)
}

func (m *model) scrollDown(lines int) {
	if ActiveBackend() == BackendTView {
		layout := m.computeTViewBandLayout()
		ex := m.scrollExtrasForNavigation(layout.scrollH)
		m.turns.ScrollDown(lines, m.scrollViewportHeightForNavigation(), ex.prefix, m.tviewScrollSuffix(ex))
		return
	}
	ex := m.scrollExtras()
	m.turns.ScrollDown(lines, m.scrollViewportHeight(), ex.prefix, ex.suffix)
}

func (m *model) scrollHint() string {
	if ActiveBackend() == BackendTView {
		layout := m.computeTViewBandLayout()
		ex := m.scrollExtrasForNavigation(layout.scrollH)
		return m.turns.ScrollHint(m.scrollViewportHeightForNavigation(), ex.prefix, m.tviewScrollSuffix(ex))
	}
	ex := m.scrollExtras()
	return m.turns.ScrollHint(m.scrollViewportHeight(), ex.prefix, ex.suffix)
}

// shouldAutoFollowTranscript reports whether new transcript lines should pin the viewport to the bottom.
// While the agent is working, always follow the latest tool/status output; when idle, respect manual scroll.
func (m *model) shouldAutoFollowTranscript() bool {
	if m.isWorking() {
		return true
	}
	return m.turns.AtBottom()
}

func (m *model) followTranscriptIfNeeded() {
	if m.shouldAutoFollowTranscript() {
		m.turns.ScrollToBottom()
	}
}
