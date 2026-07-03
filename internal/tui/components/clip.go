package components

import (
	"github.com/charmbracelet/x/ansi"
)

// ClipDisplayLine ensures a styled/plain line fits the terminal width (ANSI-aware).
func ClipDisplayLine(line string, width int) string {
	if width <= 0 || line == "" {
		return line
	}
	if ansi.StringWidth(line) <= width {
		return line
	}
	return ansi.Truncate(line, width, "…")
}

// ClipDisplayLines clips every row to width.
func ClipDisplayLines(lines []string, width int) []string {
	if len(lines) == 0 || width <= 0 {
		return lines
	}
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = ClipDisplayLine(line, width)
	}
	return out
}
