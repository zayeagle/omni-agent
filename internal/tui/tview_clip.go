package tui

import (
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
)

// stripTViewTags removes tview DynamicColors tags for width measurement.
func stripTViewTags(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	i := 0
	for i < len(s) {
		if s[i] == '[' {
			if i+1 < len(s) && s[i+1] == '[' {
				b.WriteByte('[')
				i += 2
				continue
			}
			j := strings.IndexByte(s[i:], ']')
			if j < 0 {
				break
			}
			i += j + 1
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func tviewDisplayWidth(s string) int {
	return ansi.StringWidth(stripTViewTags(s))
}

// clipTViewDisplayLine fits one rendered row to the terminal width without ellipsis.
// Shorter lines are space-padded to full width so tview clears residual cells from
// the previous frame (avoids stray characters on the right margin).
// tview color tags are excluded from width measurement.
func clipTViewDisplayLine(line string, width int) string {
	if width <= 0 {
		return line
	}
	if line == "" {
		return strings.Repeat(" ", width)
	}
	displayW := tviewDisplayWidth(line)
	if displayW > width {
		plain := stripTViewTags(line)
		if clipped, ok := clipTViewBoxPlain(plain, width); ok {
			plain = clipped
		} else if shouldTailBiasClip(plain) {
			plain = truncatePlainTail(plain, width)
		} else {
			plain = ansi.Truncate(plain, width, "")
		}
		if isTViewTaggedLine(line) {
			return clipTViewDisplayLine(plain, width)
		}
		return plain + strings.Repeat(" ", width-runewidth.StringWidth(plain))
	}
	if displayW < width {
		return line + strings.Repeat(" ", width-displayW)
	}
	return line
}

func shouldTailBiasClip(plain string) bool {
	trimmed := strings.TrimSpace(plain)
	if trimmed == "" {
		return false
	}
	if strings.Contains(trimmed, "+") || strings.Contains(trimmed, "-") {
		if strings.Contains(trimmed, "/") || strings.Contains(trimmed, "\\") {
			return true
		}
	}
	if strings.HasPrefix(trimmed, "  ") && (strings.Contains(trimmed, "/") || strings.Contains(trimmed, "\\")) {
		return true
	}
	return false
}

func truncatePlainTail(plain string, width int) string {
	if width <= 0 {
		return ""
	}
	if runewidth.StringWidth(plain) <= width {
		return plain
	}
	if width == 1 {
		return "…"
	}
	ellipsis := "…"
	ellipsisW := runewidth.StringWidth(ellipsis)
	budget := width - ellipsisW
	if budget <= 0 {
		return ansi.Truncate(plain, width, "")
	}
	for len(plain) > 0 && runewidth.StringWidth(plain) > budget {
		_, size := utf8.DecodeRuneInString(plain)
		if size <= 0 {
			break
		}
		plain = plain[size:]
	}
	return ellipsis + plain
}

func clipTViewLineWidths(lines []string, width int) []string {
	if len(lines) == 0 || width <= 0 {
		return lines
	}
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = clipTViewDisplayLine(line, width)
	}
	return out
}
