package components

import "strings"

const completionProjectLocationLabel = "Project location"

// CompletionProjectLocationLabel is the completion panel heading for projectDir.
func CompletionProjectLocationLabel() string { return completionProjectLocationLabel }

// SplitCompletionProjectSection separates the project-path tail from other completion lines.
func SplitCompletionProjectSection(lines []string) (head, project []string) {
	for i, line := range lines {
		if strings.TrimSpace(StripANSI(line)) == completionProjectLocationLabel {
			return lines[:i], lines[i:]
		}
	}
	return lines, nil
}

// CapCompletionLinesPreserveProject caps the scrollable head but always keeps project location after summary.
func CapCompletionLinesPreserveProject(lines []string, maxLines int) []string {
	head, project := SplitCompletionProjectSection(lines)
	if len(project) == 0 {
		return capCompletionLines(lines, maxLines)
	}
	reserve := len(project)
	headBudget := maxLines - reserve
	if headBudget < 6 {
		headBudget = 6
	}
	head = capCompletionLines(head, headBudget)
	return append(head, project...)
}
