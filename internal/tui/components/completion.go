package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	completionHeaderStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#34D399")).Bold(true)
	completionHeaderMuted  = lipgloss.NewStyle().Foreground(lipgloss.Color("#A1A1AA")).Bold(true)
	completionSectionStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#A1A1AA")).Bold(true)
	completionBoxStyle     = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("#059669")).
				Padding(0, 1)
	completionMutedBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("#52525B")).
				Padding(0, 1)
	completionTextStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("#D1FAE5"))
	completionReasonTextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FCA5A5"))
)

type completionKind int

const (
	completionSuccess completionKind = iota
	completionIncomplete
)

func isIterationLimitReason(reason string) bool {
	return IsIterationLimitReason(reason)
}

// IsIterationLimitReason reports whether the agent stopped only due to turn budget.
func IsIterationLimitReason(reason string) bool {
	r := strings.ToLower(strings.TrimSpace(reason))
	return strings.Contains(r, "iteration limit") || strings.Contains(r, "turn limit")
}

func completionKindOf(t *Turn) completionKind {
	if t == nil || !t.completionFailed {
		return completionSuccess
	}
	if isIterationLimitReason(t.failureReason) {
		return completionSuccess
	}
	return completionIncomplete
}

func renderCompletionHeader(t *Turn) string {
	return renderCompletionHeaderKind(completionKindOf(t))
}

func renderCompletionHeaderKind(kind completionKind) string {
	if kind == completionIncomplete {
		return completionHeaderMuted.Render("○ Task incomplete")
	}
	return completionHeaderStyle.Render("✓ Task completed")
}

// CompletionPanel is the post-task report rendered at the tail of the scroll viewport.
type CompletionPanel struct {
	Lines []string
}

// CompletionPanelLayout builds the full completion report (no collapse).
func CompletionPanelLayout(t *Turn, width int) CompletionPanel {
	out := CompletionPanel{}
	if t == nil || t.IsChatMode() || !t.ShouldShowCompletionPanel() {
		return out
	}
	if width < 20 {
		width = 60
	}
	boxWidth := width - 4
	if boxWidth < 30 {
		boxWidth = 30
	}
	inner := boxWidth - 4
	if inner < 20 {
		inner = 20
	}

	var lines []string
	lines = append(lines, renderCompletionHeader(t))
	lines = append(lines, "")

	if detail := strings.TrimSpace(t.acceptanceDetail); detail != "" {
		lines = append(lines, completionSectionStyle.Render("Acceptance results"))
		lines = append(lines, RenderMarkdownBlock(detail, inner, completionTextStyle)...)
		lines = append(lines, "")
	}

	if reason := strings.TrimSpace(t.failureReason); reason != "" && !isIterationLimitReason(reason) {
		lines = append(lines, completionSectionStyle.Render("Failure reason"))
		lines = append(lines, RenderMarkdownBlock(reason, inner, completionReasonTextStyle)...)
		lines = append(lines, "")
	}

	boxStyle := completionBoxStyle
	if completionKindOf(t) == completionIncomplete {
		boxStyle = completionMutedBoxStyle
	}
	appendCompletionTailWithDividers(&lines, t, width, boxWidth, inner, boxStyle)

	out.Lines = lines
	return out
}

func renderPlainBlock(text string, inner int, style lipgloss.Style) []string {
	var rows []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, " \t")
		if line == "" {
			rows = append(rows, "")
			continue
		}
		for _, wl := range WrapDisplayWidth(line, inner) {
			rows = append(rows, style.Render(wl))
		}
	}
	return rows
}

func completionHeaderText(t *Turn) string {
	if completionKindOf(t) == completionIncomplete {
		return "○ Task incomplete"
	}
	return "✓ Task completed"
}

// CompletionPanelLines is a convenience wrapper returning only line strings.
func CompletionPanelLines(t *Turn, width int) []string {
	return CompletionPanelLayout(t, width).Lines
}

func formatAcceptanceHeader(passed bool, passedN, totalN int) string {
	if totalN <= 0 {
		return "Acceptance results"
	}
	status := "passed"
	if !passed {
		status = "failed"
	}
	return fmt.Sprintf("Acceptance %s %d/%d", status, passedN, totalN)
}

// CompletionScrollLines renders the full completion report at the tail of the scroll viewport.
func CompletionScrollLines(t *Turn, width int) []string {
	if t == nil || t.IsChatMode() || !t.ShouldShowCompletionPanel() {
		return nil
	}
	panel := CompletionPanelLayout(t, width)
	if len(panel.Lines) == 0 {
		return CompletionLogLines(t)
	}
	return panel.Lines
}

func capCompletionLines(lines []string, maxLines int) []string {
	if maxLines <= 0 || len(lines) <= maxLines {
		return lines
	}
	out := append([]string(nil), lines[:maxLines]...)
	out = append(out, completionSectionStyle.Render("… use F2 or /copy for full report"))
	out = append(out, "")
	return out
}

// CompletionLogLines renders a minimal task-done line (fallback when panel is empty).
func CompletionLogLines(t *Turn) []string {
	if t == nil || t.IsChatMode() || !t.HasCompletion() {
		return nil
	}
	inner := 76
	if inner < 20 {
		inner = 20
	}
	width := inner + 4
	kind := completionKindOf(t)
	if kind == completionSuccess && t.acceptanceTotalN > 0 && !t.acceptancePassed {
		kind = completionIncomplete
	}
	if kind != completionSuccess {
		lines := []string{renderCompletionHeaderKind(kind), ""}
		if reason := strings.TrimSpace(t.failureReason); reason != "" {
			for _, line := range strings.Split(reason, "\n") {
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}
				lines = append(lines, completionReasonTextStyle.Render(line))
			}
			lines = append(lines, "")
		}
		appendCompletionTailWithDividers(&lines, t, width, inner+4, inner, completionMutedBoxStyle)
		return lines
	}
	lines := []string{completionHeaderStyle.Render("✓ Task completed"), ""}
	appendCompletionTailWithDividers(&lines, t, width, inner+4, inner, completionBoxStyle)
	return lines
}
