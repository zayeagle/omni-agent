package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// View renders the full TUI layout (Cursor Agent style).
//
// Fixed three-band layout (only the middle band scrolls):
//   - Top:    agent metadata header (fixed rows)
//   - Middle: transcript / tasks / completion (scrollable viewport)
//   - Bottom: input + status footer + hints (fixed rows)
func (m *model) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	if m.layoutWidth() < 1 {
		return ""
	}

	w := m.layoutWidth()
	m.turns.SetWidth(w)

	frame := m.viewFrame()
	if frame == "" {
		return ""
	}
	return frame
}

// maxLineDisplayWidth returns the widest display cell count in a rendered frame.
func maxLineDisplayWidth(frame string) int {
	max := 0
	for _, line := range strings.Split(frame, "\n") {
		if w := ansi.StringWidth(line); w > max {
			max = w
		}
	}
	return max
}

// viewFrame returns the layout string without terminal control prefixes (for tests/metrics).
func (m *model) viewFrame() string {
	if m.layoutWidth() < 1 {
		return ""
	}
	return m.assembleFrame()
}
