package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// CompletionSectionDivider separates completion report sections in the content area.
const CompletionSectionDivider = "-----------------------------"

func completionDividerLine() string {
	return completionSectionStyle.Render(CompletionSectionDivider)
}

func appendCompletionDividerBetween(lines *[]string, prevSection, nextSection bool) {
	if prevSection && nextSection {
		*lines = append(*lines, completionDividerLine())
	}
}

func appendCompletionSummaryBlock(lines *[]string, t *Turn, boxWidth, inner int, boxStyle lipgloss.Style) bool {
	if t == nil {
		return false
	}
	summary := strings.TrimSpace(t.completionMsg)
	if summary == "" {
		return false
	}
	*lines = append(*lines, completionSectionStyle.Render("Summary"))
	rows := RenderMarkdownBlock(summary, inner, completionTextStyle)
	if len(rows) > 0 {
		*lines = append(*lines, boxStyle.Width(boxWidth).Render(strings.Join(rows, "\n")))
	}
	*lines = append(*lines, "")
	return true
}

func appendCompletionFileChangesBlock(lines *[]string, t *Turn, width int) bool {
	if t == nil || len(t.fileChanges) == 0 {
		return false
	}
	*lines = append(*lines, completionSectionStyle.Render("Files changed"))
	for _, row := range FileChangeSectionLines(t, width) {
		*lines = append(*lines, row)
	}
	*lines = append(*lines, "")
	return true
}

func appendCompletionProjectBlock(lines *[]string, t *Turn, inner int) bool {
	if t == nil || strings.TrimSpace(t.projectDir) == "" {
		return false
	}
	*lines = append(*lines, completionSectionStyle.Render(completionProjectLocationLabel))
	for _, wl := range WrapDisplayWidth(t.projectDir, inner) {
		*lines = append(*lines, completionTextStyle.Render("  "+wl))
	}
	*lines = append(*lines, "")
	return true
}

// appendCompletionTailWithDividers adds Summary, Files changed, and Project location.
func appendCompletionTailWithDividers(lines *[]string, t *Turn, width, boxWidth, inner int, boxStyle lipgloss.Style) {
	hasSummary := appendCompletionSummaryBlock(lines, t, boxWidth, inner, boxStyle)
	hasFiles := false
	if len(t.fileChanges) > 0 {
		appendCompletionDividerBetween(lines, hasSummary, true)
		hasFiles = appendCompletionFileChangesBlock(lines, t, width)
	}
	if strings.TrimSpace(t.projectDir) != "" {
		appendCompletionDividerBetween(lines, hasSummary || hasFiles, true)
		appendCompletionProjectBlock(lines, t, inner)
	}
}
