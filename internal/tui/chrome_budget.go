package tui

import (
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

// chromeBudgetLogPlaceholder reserves footer rows for a wrapped run-log path before
// the path is known or when the log line would wrap mid-task.
const chromeBudgetLogPlaceholder = "/home/eagle/.local/share/omnidev-agent/logs/omnidev-agent-20260703-000000.log"

// lockChromeBudget pins the bottom chrome row count for the duration of an agent run.
// Without this, the footer can grow mid-task (scroll hint appears once transcript
// exceeds the viewport, log path wraps) and the frame briefly exceeds the terminal,
// causing Bubble Tea to clip the fixed header from the top.
func (m *model) lockChromeBudget() {
	m.chromeBudget = visualLineCount(m.worstCaseChromeContent())
}

func (m *model) unlockChromeBudget() {
	m.chromeBudget = 0
}

func (m *model) relockChromeBudget() {
	if m.isWorking() {
		m.lockChromeBudget()
	}
}

func (m *model) worstCaseChromeContent() string {
	w := m.layoutWidth()
	hasTurns := m.turns.Count() > 0
	var b strings.Builder
	b.WriteString(m.input.View(true, hasTurns, w))
	b.WriteString("\n")
	b.WriteString(components.FooterBar(
		w,
		m.modelName(),
		100,
		worstScrollHint,
		m.footerStatusExtra(),
	))
	b.WriteString("\n")
	logPath := m.footerLogPath()
	if logPath == "" {
		logPath = chromeBudgetLogPlaceholder
	}
	b.WriteString(components.FooterLogPath(w, logPath))
	if hint := components.FooterExitHint(w, m.isInSession(), wheelMouseEnabled()); hint != "" {
		b.WriteString("\n")
		b.WriteString(hint)
	}
	return strings.TrimRight(b.String(), "\n")
}
