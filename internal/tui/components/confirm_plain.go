package components

import (
	"fmt"
	"strings"
)

// renderDialogKeyPlain formats a shortcut hint safe for tview (no [key] color tags).
func renderDialogKeyPlain(key, label string) string {
	key = strings.TrimSpace(key)
	if len(key) == 1 {
		return "(" + strings.ToUpper(key) + ") " + label
	}
	return key + ": " + label
}

func renderDialogActionsPlain(actions ...string) string {
	return strings.Join(actions, "    ")
}

func plainLabelValue(label, value string) string {
	return fmt.Sprintf("%-9s%s", label, value)
}

func plainWrappedField(label string, lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(plainLabelValue(label, lines[0]))
	b.WriteString("\n")
	pad := strings.Repeat(" ", 9)
	for _, line := range lines[1:] {
		b.WriteString(pad)
		b.WriteString(line)
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func plainBox(content string) string {
	lines := strings.Split(strings.TrimRight(content, "\n"), "\n")
	if len(lines) == 0 {
		return ""
	}
	maxW := 0
	for _, line := range lines {
		if n := len(line); n > maxW {
			maxW = n
		}
	}
	var out strings.Builder
	out.WriteString("╭")
	out.WriteString(strings.Repeat("─", maxW+2))
	out.WriteString("╮\n")
	for _, line := range lines {
		out.WriteString("│ ")
		out.WriteString(line)
		out.WriteString(strings.Repeat(" ", maxW-len(line)))
		out.WriteString(" │\n")
	}
	out.WriteString("╰")
	out.WriteString(strings.Repeat("─", maxW+2))
	out.WriteString("╯")
	return strings.TrimRight(out.String(), "\n")
}

func centerPlainBlock(width int, block string) string {
	if width < 1 {
		width = 80
	}
	blockLines := strings.Split(block, "\n")
	maxW := 0
	for _, line := range blockLines {
		if n := len(line); n > maxW {
			maxW = n
		}
	}
	pad := (width - maxW) / 2
	if pad < 0 {
		pad = 0
	}
	indent := strings.Repeat(" ", pad)
	out := make([]string, len(blockLines))
	for i, line := range blockLines {
		out[i] = indent + line
	}
	return strings.Join(out, "\n")
}

// ConfirmDialogPlain renders the permission dialog without lipgloss or [key] brackets.
func ConfirmDialogPlain(width int, level, description, preview string, remainingSec int) string {
	if width < 40 {
		width = 40
	}
	innerW := width - 10
	if innerW < 28 {
		innerW = 28
	}

	tool, detail := SplitToolDescription(description)
	if tool == "" {
		tool = "command"
	}

	var content strings.Builder
	content.WriteString("Approval required")
	content.WriteString("\n\n")
	content.WriteString(plainLabelValue("Level", level))
	content.WriteString("\n")
	content.WriteString(plainLabelValue("Tool", tool))
	content.WriteString("\n")
	cmdLines := wrapCommandLines(detail, innerW-9, 4)
	if block := plainWrappedField("Command", cmdLines); block != "" {
		content.WriteString(block)
		content.WriteString("\n")
	}
	if strings.TrimSpace(preview) != "" {
		prevLines := wrapCommandLines(preview, innerW-9, 6)
		if block := plainWrappedField("Preview", prevLines); block != "" {
			content.WriteString(block)
			content.WriteString("\n")
		}
	}
	content.WriteString("\n")
	content.WriteString(renderDialogActionsPlain(
		renderDialogKeyPlain("Y", "Approve"),
		renderDialogKeyPlain("N", "Deny"),
		renderDialogKeyPlain("A", "Allow all"),
	))
	content.WriteString("\n")
	if remainingSec > 0 {
		content.WriteString(fmt.Sprintf("auto-deny in %ds", remainingSec))
	}

	return centerPlainBlock(width, plainBox(strings.TrimRight(content.String(), "\n")))
}

// CheckpointDialogPlain renders resume prompt without lipgloss.
func CheckpointDialogPlain(width int, phase string, completed, total int) string {
	if width < 40 {
		width = 40
	}
	var content strings.Builder
	content.WriteString("Checkpoint found")
	content.WriteString("\n\n")
	content.WriteString(plainLabelValue("Phase", phase))
	content.WriteString("\n")
	content.WriteString(plainLabelValue("Progress", fmt.Sprintf("%d/%d tasks done", completed, total)))
	content.WriteString("\n\n")
	content.WriteString(renderDialogActionsPlain(
		renderDialogKeyPlain("Y", "Resume"),
		renderDialogKeyPlain("N", "Start fresh"),
	))
	return centerPlainBlock(width, plainBox(strings.TrimRight(content.String(), "\n")))
}

// PlanConfirmDialogPlain renders task-plan approval without lipgloss.
func PlanConfirmDialogPlain(width int, taskCount int) string {
	if width < 40 {
		width = 40
	}
	var content strings.Builder
	content.WriteString("Task plan ready")
	content.WriteString("\n\n")
	content.WriteString(plainLabelValue("Tasks", fmt.Sprintf("%d sub-tasks — review the list above", taskCount)))
	content.WriteString("\n\n")
	content.WriteString(renderDialogActionsPlain(
		renderDialogKeyPlain("Enter", "Execute"),
		renderDialogKeyPlain("Esc", "Cancel"),
	))
	return centerPlainBlock(width, plainBox(strings.TrimRight(content.String(), "\n")))
}
