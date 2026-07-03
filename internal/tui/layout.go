package tui

import "strings"

func effectiveWidth(w int) int {
	if w < 20 {
		return 80
	}
	return w
}

func renderedLineCount(s string) int {
	return visualLineCount(s)
}

// visualLineCount counts terminal rows, ignoring a trailing newline.
func visualLineCount(s string) int {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

func (m *model) inDialog() bool {
	return m.confirming || m.checkpointing || m.planConfirming
}

func (m *model) terminalHeight() int {
	_, h := m.viewDimensions()
	if h < 10 {
		h = 24
	}
	return h
}

func (m *model) modelName() string {
	if m.cfg != nil && m.cfg.Model != "" {
		return m.cfg.Model
	}
	return "Auto"
}

// scrollHintForLayout returns the footer scroll hint for the given scroll viewport height.
func (m *model) scrollHintForLayout(scrollH int) string {
	if m.inDialog() {
		return ""
	}
	ex := m.scrollExtras()
	return m.turns.ScrollHint(scrollH, ex.prefix, ex.suffix)
}

// measureChromeLines counts input + footer rows using worst-case scroll hint when
// the middle band can scroll or the user has scrolled up, so chrome height stays
// stable while scrolling.
func (m *model) measureChromeLines(scrollH int) int {
	if m.inDialog() {
		return 0
	}
	if m.chromeBudget > 0 {
		return m.chromeBudget
	}
	hint := ""
	if m.turns.Count() > 0 {
		ex := m.scrollExtras()
		if len(m.turns.CombinedLines(ex.prefix, ex.suffix)) > scrollH || !m.turns.AtBottom() {
			hint = worstScrollHint
		}
	}
	return visualLineCount(m.buildChromeContent(m.layoutWidth(), scrollH, hint))
}

// computeViewLayout derives exact row budgets so header + scroll + chrome == terminal height.
func (m *model) computeViewLayout() viewLayout {
	h := m.effectiveHeight()
	headerH := m.headerLineCount()

	if m.inDialog() {
		scrollH := h - headerH
		if scrollH < 3 {
			scrollH = 3
		}
		return viewLayout{headerH: headerH, scrollH: scrollH}
	}

	scrollH := 3
	for i := 0; i < 6; i++ {
		chromeH := m.measureChromeLines(scrollH)
		next := h - headerH - chromeH
		if next < 3 {
			next = 3
		}
		if next == scrollH {
			return viewLayout{headerH: headerH, scrollH: scrollH, chromeH: chromeH}
		}
		scrollH = next
	}
	chromeH := m.measureChromeLines(scrollH)
	return viewLayout{headerH: headerH, scrollH: scrollH, chromeH: chromeH}
}

func (m *model) headerLineCount() int {
	w := m.layoutWidth()
	n := visualLineCount(m.buildHeader(w))
	if n < 1 {
		return 1
	}
	return n
}

func (m *model) chromeLineCount(working bool) int {
	_ = working
	return m.computeViewLayout().chromeH
}

func (m *model) scrollRegionHeight() int {
	return m.computeViewLayout().scrollH
}

// viewLineCount returns how many terminal rows View() occupies (for tests).
func (m *model) viewLineCount() int {
	return visualLineCount(m.viewFrame())
}

// frameRegions splits the rendered view into fixed header, scrollable middle, fixed chrome.
func (m *model) frameRegions() (header, middle, chrome string) {
	view := m.viewFrame()
	lines := strings.Split(strings.TrimRight(view, "\n"), "\n")
	if view == "" {
		return "", "", ""
	}
	layout := m.computeViewLayout()
	if len(lines) < layout.headerH {
		return view, "", ""
	}
	header = strings.Join(lines[:layout.headerH], "\n")
	rest := lines[layout.headerH:]
	if m.inDialog() {
		return header, strings.Join(rest, "\n"), ""
	}
	midEnd := layout.scrollH
	if len(rest) < midEnd {
		midEnd = len(rest)
	}
	middle = strings.Join(rest[:midEnd], "\n")
	chrome = strings.Join(rest[midEnd:], "\n")
	return header, middle, chrome
}
