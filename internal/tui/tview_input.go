package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
)

const (
	tviewInputBoxTopLeft     = "╭"
	tviewInputBoxTopRight    = "╮"
	tviewInputBoxBottomLeft  = "╰"
	tviewInputBoxBottomRight = "╯"
	tviewInputBoxHorizontal  = "─"
	tviewInputBoxVertical    = "│"
	tviewInputCursorBlock    = "▌"
)

// buildTViewInputBox renders a bordered input area with a visible cursor.
// Color tags are foreground-only — never set background (avoids gray bands on WSL).
func buildTViewInputBox(m *model, width, totalRows int) []string {
	if width < 20 {
		width = 80
	}
	if totalRows < 3 {
		totalRows = 3
	}
	innerRows := totalRows - 2
	innerW := width - 4
	if innerW < 10 {
		innerW = 10
	}

	working := m.isWorking()
	pv := m.input.PlainView(working, m.turns.Count() > 0, innerW)

	top := tviewStyleBoxEdge(tviewPlainBoxTop(width))
	bottom := tviewStyleBoxEdge(tviewPlainBoxBottom(width))

	inner := make([]string, innerRows)
	for i := 0; i < innerRows; i++ {
		line := ""
		if i < len(pv.Lines) {
			line = pv.Lines[i]
		}
		switch {
		case pv.ShowCursor && i == pv.CursorRow:
			plain := tviewPlainBoxSideRowWithCursor(line, pv.CursorCol, width)
			inner[i] = tviewStyleBoxSideRow(plain, false, true)
		default:
			plain := tviewPlainBoxSideRow(line, width)
			inner[i] = tviewStyleBoxSideRow(plain, pv.Disabled && strings.TrimSpace(line) != "", false)
		}
	}

	out := append([]string{top}, inner...)
	out = append(out, bottom)
	return fitLines(out, totalRows)
}

func tviewInputInnerLineCount(m *model, innerW int) int {
	working := m.isWorking()
	pv := m.input.PlainView(working, m.turns.Count() > 0, innerW)
	if n := len(pv.Lines); n > 0 {
		return n
	}
	return 3
}

func tviewPlainBoxTop(width int) string {
	if width < 2 {
		return strings.Repeat(tviewInputBoxHorizontal, width)
	}
	return tviewInputBoxTopLeft + strings.Repeat(tviewInputBoxHorizontal, width-2) + tviewInputBoxTopRight
}

func tviewPlainBoxBottom(width int) string {
	if width < 2 {
		return strings.Repeat(tviewInputBoxHorizontal, width)
	}
	return tviewInputBoxBottomLeft + strings.Repeat(tviewInputBoxHorizontal, width-2) + tviewInputBoxBottomRight
}

func tviewPlainBoxSideRow(content string, totalWidth int) string {
	left := tviewInputBoxVertical + " "
	right := " " + tviewInputBoxVertical
	lw := runewidth.StringWidth(left)
	rw := runewidth.StringWidth(right)
	budget := totalWidth - lw - rw
	if budget < 0 {
		budget = 0
	}
	content = padPlainDisplayWidth(strings.TrimRight(content, " \t"), budget)
	return left + content + right
}

func tviewPlainBoxSideRowWithCursor(content string, col, totalWidth int) string {
	left := tviewInputBoxVertical + " "
	right := " " + tviewInputBoxVertical
	lw := runewidth.StringWidth(left)
	rw := runewidth.StringWidth(right)
	budget := totalWidth - lw - rw
	if budget < 0 {
		budget = 0
	}
	content = padPlainDisplayWidth(content, budget)
	before, at, after := splitPlainAtDisplayCol(content, col)
	if at == tviewInputCursorBlock {
		at = " "
	}
	if at == "" && col >= runewidth.StringWidth(content) {
		content = before + tviewInputCursorBlock + after
	} else {
		content = before + tviewInputCursorBlock + at + after
	}
	if runewidth.StringWidth(content) > budget {
		content = ansi.Truncate(content, budget, "")
	}
	if runewidth.StringWidth(content) < budget {
		content += strings.Repeat(" ", budget-runewidth.StringWidth(content))
	}
	return left + content + right
}

func tviewStyleBoxEdge(plain string) string {
	return "[#9CA3AF]" + tviewEscape(plain) + tviewColorReset()
}

func tviewStyleBoxSideRow(plain string, dimContent, hasCursor bool) string {
	left, inner, right, ok := splitBoxSidePlain(plain)
	if !ok {
		return tviewStyleBoxEdge(plain)
	}
	var mid string
	switch {
	case hasCursor && strings.Contains(inner, tviewInputCursorBlock):
		idx := strings.Index(inner, tviewInputCursorBlock)
		mid = tviewEscape(inner[:idx]) +
			"[#FDE047]"+tviewInputCursorBlock+tviewColorReset() +
			tviewEscape(inner[idx+len(tviewInputCursorBlock):])
	case dimContent && strings.TrimSpace(inner) != "":
		mid = "[#6B7280]" + tviewEscape(inner) + tviewColorReset()
	default:
		mid = tviewEscape(inner)
	}
	return tviewStyleBoxEdge(left) + mid + tviewStyleBoxEdge(right)
}

func splitBoxSidePlain(plain string) (left, inner, right string, ok bool) {
	left = tviewInputBoxVertical + " "
	right = " " + tviewInputBoxVertical
	if !strings.HasPrefix(plain, left) || !strings.HasSuffix(plain, right) {
		return "", "", "", false
	}
	inner = plain[len(left) : len(plain)-len(right)]
	return left, inner, right, true
}

func tviewBoxTop(width int) string {
	return tviewStyleBoxEdge(tviewPlainBoxTop(width))
}

func tviewBoxBottom(width int) string {
	return tviewStyleBoxEdge(tviewPlainBoxBottom(width))
}

func tviewBoxRow(content string) string {
	return tviewStyleBoxSideRow(tviewPlainBoxSideRow(content, 80), false, false)
}

func tviewColorReset() string {
	return "[-:-]"
}

func tviewDimText(line string) string {
	if strings.TrimSpace(line) == "" {
		return ""
	}
	return "[#6B7280]" + tviewEscape(line) + tviewColorReset()
}

func tviewLineWithCursor(line string, col int) string {
	if col < 0 {
		return tviewEscape(line)
	}
	before, at, after := splitPlainAtDisplayCol(line, col)
	if at == tviewInputCursorBlock {
		at = ""
	}
	cursor := "[#FDE047]" + tviewInputCursorBlock + tviewColorReset()
	return tviewEscape(before) + cursor + tviewEscape(at+after)
}

func splitPlainAtDisplayCol(line string, col int) (before, at, after string) {
	if col < 0 {
		return line, "", ""
	}
	w := 0
	runes := []rune(line)
	for i, r := range runes {
		rw := runewidth.RuneWidth(r)
		if w+rw > col {
			return string(runes[:i]), string(r), string(runes[i+1:])
		}
		w += rw
	}
	return line, "", ""
}

func padPlainDisplayWidth(line string, width int) string {
	if width <= 0 {
		return line
	}
	lineW := ansi.StringWidth(line)
	if lineW >= width {
		return ansi.Truncate(line, width, "")
	}
	return line + strings.Repeat(" ", width-lineW)
}

// clipTViewBoxPlain trims overflow while preserving box corners and side borders.
func clipTViewBoxPlain(plain string, width int) (string, bool) {
	if width <= 0 {
		return plain, false
	}
	if runewidth.StringWidth(plain) <= width {
		return plain, false
	}
	if strings.HasPrefix(plain, tviewInputBoxTopLeft) && strings.HasSuffix(plain, tviewInputBoxTopRight) {
		mid := width - 2
		if mid < 0 {
			mid = 0
		}
		return tviewInputBoxTopLeft + strings.Repeat(tviewInputBoxHorizontal, mid) + tviewInputBoxTopRight, true
	}
	if strings.HasPrefix(plain, tviewInputBoxBottomLeft) && strings.HasSuffix(plain, tviewInputBoxBottomRight) {
		mid := width - 2
		if mid < 0 {
			mid = 0
		}
		return tviewInputBoxBottomLeft + strings.Repeat(tviewInputBoxHorizontal, mid) + tviewInputBoxBottomRight, true
	}
	if left, inner, right, ok := splitBoxSidePlain(plain); ok {
		lw := runewidth.StringWidth(left)
		rw := runewidth.StringWidth(right)
		budget := width - lw - rw
		if budget < 0 {
			budget = 0
		}
		inner = ansi.Truncate(inner, budget, "")
		return left + inner + right, true
	}
	return plain, false
}
