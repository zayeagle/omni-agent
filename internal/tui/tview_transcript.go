package tui

import (
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func (m *model) tviewScrollableSuffix(ex scrollExtras) []string {
	if len(ex.tviewCompletionBody) > 0 {
		return append([]string(nil), ex.tviewCompletionBody...)
	}
	return nil
}

// tviewFullScrollSuffix is the entire completion tail (body + pin) for unified scroll when pin budget is exceeded.
func (m *model) tviewFullScrollSuffix(ex scrollExtras) []string {
	var suffix []string
	if len(ex.suffixTasks) > 0 {
		suffix = append(suffix, ex.suffixTasks...)
	}
	if len(ex.tviewCompletionBody) > 0 {
		suffix = append(suffix, ex.tviewCompletionBody...)
	}
	if len(ex.tviewCompletionPin) > 0 {
		suffix = append(suffix, ex.tviewCompletionPin...)
	}
	return suffix
}

func (m *model) tviewPinnedTail(ex scrollExtras) []string {
	var tail []string
	if len(ex.suffixTasks) > 0 {
		tail = append(tail, ex.suffixTasks...)
	}
	if len(ex.tviewCompletionPin) > 0 {
		tail = append(tail, ex.tviewCompletionPin...)
	}
	return tail
}

func (m *model) tviewPinnedTailFlat(ex scrollExtras) []string {
	return components.FlattenViewportLines(m.tviewPinnedTail(ex))
}

func (m *model) tviewPinnedTailRows(ex scrollExtras) int {
	return len(m.tviewPinnedTailFlat(ex))
}

func (m *model) conversationScrollExtras(ex scrollExtras) scrollExtras {
	ex.tviewCompletionPin = nil
	ex.suffixTasks = nil
	ex.suffix = nil
	if len(ex.tviewCompletionBody) == 0 {
		ex.tviewCompletionBody = nil
	}
	return ex
}

func (m *model) renderTViewPinnedTailLines(tail []string, width int) []string {
	flat := components.FlattenViewportLines(tail)
	out := make([]string, 0, len(flat))
	for _, line := range flat {
		if isTViewTaggedLine(line) {
			out = append(out, clipTViewDisplayLine(line, width))
			continue
		}
		plain := tviewEscape(tviewPlain(line))
		out = append(out, clipTViewDisplayLine(plain, width))
	}
	return out
}

func padTViewLinesToRows(lines []string, rows, width int) []string {
	if rows < 0 {
		rows = 0
	}
	out := make([]string, 0, rows)
	for _, line := range lines {
		out = append(out, clipTViewDisplayLine(line, width))
		if len(out) >= rows {
			return out[:rows]
		}
	}
	for len(out) < rows {
		out = append(out, strings.Repeat(" ", width))
	}
	return out
}

func (m *model) buildTViewScrollLines(scrollH int, ex scrollExtras, width int) []string {
	return m.buildTViewScrollLinesWithSuffix(scrollH, ex, m.tviewScrollableSuffix(ex), width)
}

func (m *model) buildTViewScrollLinesWithSuffix(scrollH int, ex scrollExtras, suffix []string, width int) []string {
	visible, start := m.turns.ViewScrollLines(scrollH, ex.prefix, suffix)
	if len(visible) == 0 {
		return nil
	}

	out := make([]string, 0, len(visible))
	for _, line := range visible {
		if isTViewTaggedLine(line) {
			out = append(out, clipTViewDisplayLine(line, width))
			continue
		}
		plain := tviewEscape(tviewPlain(line))
		out = append(out, clipTViewDisplayLine(plain, width))
	}
	_ = start
	return out
}

func (m *model) buildTViewContentBand(scrollH int, w int) []string {
	ex := m.scrollExtras()
	if !m.tviewPinsTail(ex, scrollH) {
		return fitTViewBand(m.buildTViewScrollLines(scrollH, ex, w), scrollH, w)
	}
	tail := m.fitTViewPinnedTailDisplay(ex, scrollH, w)
	if len(tail) > scrollH-tviewPinnedTailMinConvRows {
		// Tail taller than pin budget — unified scroll keeps all lines reachable without hard truncation.
		return fitTViewBand(m.buildTViewScrollLinesWithSuffix(scrollH, ex, m.tviewFullScrollSuffix(ex), w), scrollH, w)
	}
	convH := scrollH - len(tail)
	if convH < 0 {
		convH = 0
	}
	convEx := m.conversationScrollExtras(ex)
	conv := padTViewLinesToRows(m.buildTViewScrollLines(convH, convEx, w), convH, w)
	out := append(conv, tail...)
	if len(out) != scrollH {
		if len(out) > scrollH {
			return out[len(out)-scrollH:]
		}
		for len(out) < scrollH {
			out = append(out, strings.Repeat(" ", w))
		}
	}
	return out
}

// buildTViewScrollTranscript joins scroll lines for tests.
func (m *model) buildTViewScrollTranscript(scrollH int, ex scrollExtras) string {
	return strings.Join(m.buildTViewContentBand(scrollH, m.layoutWidth()), "\n")
}

func splitTViewPlainLines(block string) []string {
	block = strings.TrimRight(block, "\n")
	if block == "" {
		return nil
	}
	out := strings.Split(block, "\n")
	for i, line := range out {
		out[i] = tviewEscape(line)
	}
	return out
}

func isTViewTaggedLine(line string) bool {
	return strings.Contains(line, "[#") || strings.Contains(line, "[::") || strings.Contains(line, "[-")
}
