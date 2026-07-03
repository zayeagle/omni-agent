package components

import "strings"

// IsMarkdownTableSeparator reports markdown table divider rows (|---|---|).
func IsMarkdownTableSeparator(line string) bool {
	trimmed := strings.TrimSpace(line)
	if !strings.Contains(trimmed, "|") {
		return false
	}
	stripped := strings.ReplaceAll(trimmed, "|", "")
	stripped = strings.ReplaceAll(stripped, "-", "")
	stripped = strings.ReplaceAll(stripped, ":", "")
	stripped = strings.ReplaceAll(stripped, " ", "")
	return stripped == ""
}

// SanitizeTerminalTableLine converts markdown table rows to plain text without pipe columns.
// Separator rows are dropped. Non-table lines are returned unchanged.
func SanitizeTerminalTableLine(line string) string {
	trimmed := strings.TrimSpace(line)
	if !strings.Contains(trimmed, "|") {
		return line
	}
	if IsMarkdownTableSeparator(trimmed) {
		return ""
	}
	if strings.Count(trimmed, "|") < 2 {
		return line
	}
	parts := strings.Split(trimmed, "|")
	var cells []string
	for _, p := range parts {
		if c := strings.TrimSpace(p); c != "" {
			cells = append(cells, c)
		}
	}
	if len(cells) < 2 {
		return line
	}
	return strings.Join(cells, " · ")
}
