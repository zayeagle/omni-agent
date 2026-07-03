package tui

import (
	"fmt"
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

// tviewDividerRows is one labeled separator per band (header / content / input / footer).
const tviewDividerRows = 4

const (
	tviewMinContentRows = 3
	tviewMinInputRows   = 3
	tviewMinFooterRows  = 2
	tviewMinHeaderRows  = 1
)

type tviewBandLayout struct {
	headerH  int
	scrollH  int
	inputH   int
	footerH  int
	dividers int
}

func (m *model) computeTViewBandLayout() tviewBandLayout {
	h := m.effectiveHeight()
	w := m.layoutWidth()
	headerH := len(components.AgentHeaderPlain(m.headerInfo(), w))
	if headerH < tviewMinHeaderRows {
		headerH = tviewMinHeaderRows
	}

	if m.inDialog() {
		scrollH := h - headerH - 2
		if scrollH < tviewMinContentRows {
			scrollH = tviewMinContentRows
		}
		return tviewBandLayout{headerH: headerH, scrollH: scrollH, dividers: 2}
	}

	inputInnerW := w - 4
	if inputInnerW < 10 {
		inputInnerW = 10
	}
	inputInnerH := tviewInputInnerLineCount(m, inputInnerW)
	if inputInnerH < tviewMinInputRows {
		inputInnerH = tviewMinInputRows
	}
	inputH := inputInnerH + 2

	ex := m.scrollExtras()
	scrollHForHint := h - tviewDividerRows - headerH - inputH - tviewMinFooterRows
	if scrollHForHint < tviewMinContentRows {
		scrollHForHint = tviewMinContentRows
	}
	navEx := ex
	if m.tviewPinsTail(ex, scrollHForHint) {
		navEx = m.conversationScrollExtras(ex)
	}
	hint := m.turns.ScrollHint(scrollHForHint, navEx.prefix, m.tviewScrollSuffix(navEx))
	footerH := visualLineCount(m.tviewFooterPlainText(w, scrollHForHint, hint))
	if footerH < tviewMinFooterRows {
		footerH = tviewMinFooterRows
	}

	scrollH := h - tviewDividerRows - headerH - inputH - footerH
	if scrollH < tviewMinContentRows {
		need := tviewDividerRows + headerH + inputH + footerH + tviewMinContentRows
		if need > h {
			deficit := need - h
			if cut := minInt(deficit, footerH-tviewMinFooterRows); cut > 0 {
				footerH -= cut
				deficit -= cut
			}
			if deficit > 0 {
				if cut := minInt(deficit, inputH-(tviewMinInputRows+2)); cut > 0 {
					inputH -= cut
					deficit -= cut
				}
			}
		}
		scrollH = h - tviewDividerRows - headerH - inputH - footerH
		if scrollH < tviewMinContentRows {
			scrollH = tviewMinContentRows
		}
	}

	return tviewBandLayout{
		headerH:  headerH,
		scrollH:  scrollH,
		inputH:   inputH,
		footerH:  footerH,
		dividers: tviewDividerRows,
	}
}

func (m *model) tviewScrollSuffix(ex scrollExtras) []string {
	if suffix := m.tviewScrollableSuffix(ex); len(suffix) > 0 {
		return suffix
	}
	return append([]string(nil), ex.suffixTasks...)
}

func (m *model) tviewFooterPlainText(w, scrollH int, hint string) string {
	footerText := tviewPlain(m.buildFooterContent(w, scrollH, hint))
	footerText = strings.TrimSpace(footerText)
	if footerText != "" {
		footerText += "\n"
	}
	footerText += fmt.Sprintf("TUI: %s · Ctrl+T switch", BackendLabel(ActiveBackend()))
	return footerText
}

func fitTViewBand(lines []string, rows, width int) []string {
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

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func tviewFrameLineBudget(layout tviewBandLayout) int {
	if layout.dividers == 2 {
		return layout.dividers + layout.headerH + layout.scrollH
	}
	return layout.dividers + layout.headerH + layout.scrollH + layout.inputH + layout.footerH
}
