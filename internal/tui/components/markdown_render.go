package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

var (
	markdownBoldStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#D1FAE5"))
	markdownCodeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#7DD3FC"))
	markdownCodeBlock = lipgloss.NewStyle().Foreground(lipgloss.Color("#A5F3FC"))
)

// RenderMarkdownBlock renders lightweight markdown for bubbletea/lipgloss surfaces.
func RenderMarkdownBlock(text string, inner int, base lipgloss.Style) []string {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	if inner < 12 {
		inner = 12
	}
	var rows []string
	for _, block := range ParseMarkdownBlocks(text) {
		switch block.Kind {
		case MarkdownCode:
			for _, line := range block.Lines {
				line = strings.TrimRight(line, " \t")
				if line == "" {
					rows = append(rows, "")
					continue
				}
				prefix := "  "
				for _, wl := range WrapDisplayWidth(prefix+line, inner) {
					rows = append(rows, markdownCodeBlock.Render(wl))
				}
			}
		default:
			for _, line := range block.Lines {
				line = strings.TrimRight(line, " \t")
				line = SanitizeTerminalTableLine(line)
				if line == "" {
					continue
				}
				rows = append(rows, renderMarkdownLine(line, inner, base)...)
			}
		}
	}
	return rows
}

func renderMarkdownLine(line string, inner int, base lipgloss.Style) []string {
	plain := InlinePlainText(line)
	if runewidth.StringWidth(plain) <= inner {
		return []string{renderInlineRunsLipgloss(ParseInlineRuns(line), base)}
	}
	var rows []string
	for _, wl := range WrapDisplayWidth(plain, inner) {
		rows = append(rows, base.Render(wl))
	}
	return rows
}

func renderInlineRunsLipgloss(runs []StyledRun, base lipgloss.Style) string {
	if len(runs) == 0 {
		return ""
	}
	var b strings.Builder
	for _, r := range runs {
		switch {
		case r.Code:
			b.WriteString(markdownCodeStyle.Render(r.Text))
		case r.Bold:
			b.WriteString(markdownBoldStyle.Render(r.Text))
		default:
			b.WriteString(base.Render(r.Text))
		}
	}
	return b.String()
}
