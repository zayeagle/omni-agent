package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	footerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#9CA3AF"))
)

// FooterExitHint renders a persistent hint for leaving or interrupting the agent.
func FooterExitHint(width int, inSession bool, wheelScroll bool) string {
	if width < 20 {
		width = 80
	}
	scroll := "↑↓ scroll"
	if wheelScroll {
		scroll = "↑↓/wheel scroll"
	}
	selectHint := "drag to select"
	if wheelScroll {
		selectHint = "Shift+drag to select"
	}
	var hint string
	if inSession {
		hint = "Ctrl+C interrupt · quit/exit leave · " + scroll + " · " + selectHint + " · Ctrl+Y yolo"
	} else {
		hint = "Ctrl+C exit · quit or exit · " + scroll + " · " + selectHint + " · Ctrl+Y yolo"
	}
	lines := WrapDisplayWidth(hint, width)
	if len(lines) == 0 {
		return ""
	}
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = footerStyle.Render(line)
	}
	return strings.Join(out, "\n")
}

// FooterBar renders model · context% · hints, wrapped to terminal width.
func FooterBar(width int, modelName string, contextPct float64, scrollHint, extra string) string {
	if width < 20 {
		width = 80
	}
	parts := []string{modelName, formatContextPct(contextPct)}
	if scrollHint != "" {
		parts = append(parts, scrollHint)
	}
	if extra != "" {
		parts = append(parts, extra)
	}
	plain := strings.Join(parts, " · ")
	lines := WrapDisplayWidth(plain, width)
	if len(lines) == 0 {
		return ""
	}
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = footerStyle.Render(line)
	}
	return strings.Join(out, "\n")
}

// FooterLogPath renders the run log path on its own line below the status bar.
func FooterLogPath(width int, logPath string) string {
	if width < 20 {
		width = 80
	}
	logPath = strings.TrimSpace(logPath)
	if logPath == "" {
		return ""
	}
	line := "log: " + logPath
	lines := WrapDisplayWidth(line, width)
	if len(lines) == 0 {
		return ""
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = footerStyle.Render(l)
	}
	return strings.Join(out, "\n")
}

func formatContextPct(pct float64) string {
	if pct < 1 && pct > 0 {
		return fmt.Sprintf("%.1f%%", pct)
	}
	return fmt.Sprintf("%.0f%%", pct)
}
