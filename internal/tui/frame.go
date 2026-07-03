package tui

import (
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

// worstScrollHint reserves footer rows so chrome height stays stable while scrolling.
const worstScrollHint = "scroll 9999/9999 · End latest"

// viewLayout pins header / scroll / chrome to exact terminal row budgets.
// Only the scroll region (middle) moves on scroll; header and chrome stay fixed.
type viewLayout struct {
	headerH int
	scrollH int
	chromeH int
}

func (m *model) buildHeader(w int) string {
	return strings.TrimRight(components.AgentHeader(m.headerInfo(), w), "\n")
}

func (m *model) buildScrollContent(layout viewLayout, w int) string {
	if m.inDialog() || layout.scrollH <= 0 {
		return ""
	}
	ex := m.scrollExtras()
	visible, _ := m.turns.ViewScroll(layout.scrollH, ex.prefix, ex.suffix)
	return visible
}

func (m *model) buildChromeContent(w int, scrollH int, scrollHint string) string {
	if m.inDialog() {
		return ""
	}
	working := m.isWorking()
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(m.input.View(working, m.turns.Count() > 0, w))
	b.WriteString("\n")
	b.WriteString(m.buildFooterContent(w, scrollH, scrollHint))
	return strings.TrimRight(b.String(), "\n")
}

// buildFooterContent renders status bar + log path + exit hints (no input row).
func (m *model) buildFooterContent(w int, scrollH int, scrollHint string) string {
	if m.inDialog() {
		return ""
	}
	var b strings.Builder
	b.WriteString(components.FooterBar(
		w,
		m.modelName(),
		contextUsagePct(m.agent),
		scrollHint,
		m.footerStatusExtra(),
	))
	if p := m.footerLogPath(); p != "" {
		b.WriteString("\n")
		b.WriteString(components.FooterLogPath(w, p))
	}
	if hint := components.FooterExitHint(w, m.isInSession(), wheelMouseEnabled()); hint != "" {
		b.WriteString("\n")
		b.WriteString(hint)
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m *model) buildDialogContent(w int, working bool) string {
	var b strings.Builder
	if working {
		b.WriteString(components.WorkingIndicator(m.spinnerFrame, m.workingLabel(), w))
		b.WriteString("\n")
	}
	switch {
	case m.confirming:
		dialog := components.ConfirmDialog(w, m.confirmLevel, m.confirmDescription, m.confirmPreview, m.confirmTimeout)
		b.WriteString(components.ConfirmOverlay(w, dialog))
	case m.checkpointing:
		dialog := components.CheckpointDialog(w, m.checkpointPhase, m.checkpointDone, m.checkpointTotal)
		b.WriteString(components.ConfirmOverlay(w, dialog))
	case m.planConfirming:
		taskCount := 0
		if t := m.currentTurn(); t != nil {
			taskCount = len(t.Tasks)
		}
		dialog := components.PlanConfirmDialog(w, taskCount)
		b.WriteString(components.ConfirmOverlay(w, dialog))
	}
	return strings.TrimRight(b.String(), "\n")
}

func bandLines(block string, width, targetLines int) []string {
	if targetLines <= 0 {
		return nil
	}
	clipped := clipViewportBlock(block, width, targetLines)
	lines := strings.Split(clipped, "\n")
	if len(lines) != targetLines {
		lines = fitLines(lines, targetLines)
	}
	return clipLineWidths(lines, width)
}

func (m *model) renderFrameLines(layout viewLayout, width int) []string {
	w := width
	if w < 20 {
		w = effectiveWidth(width)
	}
	total := layout.headerH + layout.scrollH + layout.chromeH
	if m.inDialog() {
		total = layout.headerH + layout.scrollH
	}
	lines := make([]string, 0, total)

	lines = append(lines, bandLines(m.buildHeader(w), w, layout.headerH)...)

	if m.inDialog() {
		lines = append(lines, bandLines(m.buildDialogContent(w, m.isWorking()), w, layout.scrollH)...)
		return lines
	}

	lines = append(lines, bandLines(m.buildScrollContent(layout, w), w, layout.scrollH)...)
	hint := m.scrollHintForLayout(layout.scrollH)
	lines = append(lines, bandLines(m.buildChromeContent(w, layout.scrollH, hint), w, layout.chromeH)...)
	return lines
}

func (m *model) renderFrame(layout viewLayout) string {
	width, _ := m.viewDimensions()
	return strings.Join(m.renderFrameLines(layout, width), "\n")
}

// assembleFrame builds the full view: fixed header, fixed chrome, only middle scrolls.
//
// Fast path: render once with the pre-computed layout. Only iterate if the
// rendered output disagrees with the budget (rare, e.g. very narrow terminal).
// The old 48-iteration loop with a full re-render on every pass caused measurable
// CPU cost on every View() call; the new approach renders at most twice.
func (m *model) assembleFrame() string {
	width := m.layoutWidth()
	h := m.effectiveHeight()
	layout := m.computeViewLayout()

	// First attempt — render with the computed layout.
	lines := m.renderFrameLines(layout, width)
	switch {
	case len(lines) == h:
		return strings.Join(lines, "\n")
	case len(lines) < h:
		return strings.Join(fitLines(lines, h), "\n")
	}

	// Overflow: shrink scroll band and re-render once.
	overflow := len(lines) - h
	layout.scrollH -= overflow
	if layout.scrollH < 1 {
		layout.scrollH = 1
	}
	layout.chromeH = m.measureChromeLines(layout.scrollH)
	maxScroll := h - layout.headerH - layout.chromeH
	if maxScroll < 1 {
		maxScroll = 1
	}
	if layout.scrollH > maxScroll {
		layout.scrollH = maxScroll
	}

	lines = m.renderFrameLines(layout, width)
	switch {
	case len(lines) == h:
		return strings.Join(lines, "\n")
	case len(lines) < h:
		return strings.Join(fitLines(lines, h), "\n")
	}

	// Still overflowing after two renders — clip without another full re-render.
	lines = preserveHeaderChrome(lines, layout, h)
	frame := strings.Join(lines, "\n")
	return m.enforceFrameBounds(frame, layout, width, h)
}

// enforceFrameBounds is a final guard: clip every row to layout width and exact height
// so a long tool-result line appearing mid-task cannot soft-wrap past the terminal.
func (m *model) enforceFrameBounds(frame string, layout viewLayout, width, height int) string {
	if frame == "" || height <= 0 {
		return frame
	}
	lines := strings.Split(strings.TrimRight(frame, "\n"), "\n")
	lines = clipLineWidths(lines, width)
	if len(lines) > height {
		lines = preserveHeaderChrome(lines, layout, height)
	}
	return strings.Join(fitLines(lines, height), "\n")
}

func fitLines(lines []string, target int) []string {
	if target <= 0 {
		return nil
	}
	if len(lines) > target {
		return lines[:target]
	}
	for len(lines) < target {
		lines = append(lines, "")
	}
	return lines
}

func clipLineWidths(lines []string, width int) []string {
	if width <= 0 || len(lines) == 0 {
		return lines
	}
	return components.ClipDisplayLines(lines, width)
}

// preserveHeaderChrome shrinks only the middle band when the frame still exceeds height.
func preserveHeaderChrome(lines []string, layout viewLayout, height int) []string {
	if len(lines) <= height {
		return fitLines(lines, height)
	}

	headN := layout.headerH
	chromeN := layout.chromeH
	if headN > height {
		headN = height
	}
	if headN+chromeN > height {
		chromeN = height - headN
		if chromeN < 0 {
			chromeN = 0
		}
	}
	midN := height - headN - chromeN
	if midN < 0 {
		midN = 0
	}

	var out []string
	if headN > 0 {
		header := lines[:min(headN, len(lines))]
		out = append(out, fitLines(header, headN)...)
	}

	midStart := headN
	midEnd := len(lines) - chromeN
	if midEnd < midStart {
		midEnd = midStart
	}
	middle := lines[midStart:midEnd]
	if len(middle) > midN {
		middle = middle[len(middle)-midN:]
	}
	out = append(out, fitLines(middle, midN)...)

	if chromeN > 0 {
		chromeStart := len(lines) - chromeN
		if chromeStart < 0 {
			chromeStart = 0
		}
		chrome := lines[chromeStart:]
		out = append(out, fitLines(chrome, chromeN)...)
	}
	return fitLines(out, height)
}
