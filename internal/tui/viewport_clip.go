package tui

import (
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

// fitVisualLines pads or truncates a single band to exactly targetLines rows.
// Used per header/scroll/chrome band — never on the full assembled frame.
func fitVisualLines(text string, targetLines int) string {
	if targetLines <= 0 {
		return ""
	}
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if text == "" {
		lines = nil
	}
	if len(lines) > targetLines {
		lines = lines[:targetLines]
	}
	for len(lines) < targetLines {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

// padVisualLinesBottom appends empty rows at the bottom only (never truncates).
func padVisualLinesBottom(text string, targetLines int) string {
	if targetLines <= 0 {
		return ""
	}
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if text == "" {
		lines = nil
	}
	for len(lines) < targetLines {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func clipViewportBlock(text string, width, targetLines int) string {
	if text == "" {
		return fitVisualLines("", targetLines)
	}
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	lines = components.ClipDisplayLines(lines, width)
	return fitVisualLines(strings.Join(lines, "\n"), targetLines)
}

// padToVisualLines is an alias used by the scroll viewport clipper.
func padToVisualLines(text string, maxLines int) string {
	return fitVisualLines(text, maxLines)
}
