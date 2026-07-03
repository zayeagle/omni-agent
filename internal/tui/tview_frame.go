package tui

import (
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

// tviewFrame is the stripped text placed into tview panes (test helper).
type tviewFrame struct {
	Header     string
	Transcript string
	Input      string
	Footer     string
}

func renderTViewFrame(m *model) tviewFrame {
	layout := m.computeTViewBandLayout()
	w := m.layoutWidth()
	navEx := m.scrollExtrasForNavigation(layout.scrollH)
	hint := m.turns.ScrollHint(layout.scrollH, navEx.prefix, m.tviewScrollSuffix(navEx))

	header := strings.Join(fitTViewBand(splitTViewLines(strings.Join(components.AgentHeaderPlain(m.headerInfo(), w), "\n")), layout.headerH, w), "\n")
	transcript := strings.Join(m.buildTViewContentBand(layout.scrollH, w), "\n")
	input := strings.Join(fitTViewBand(buildTViewInputBox(m, w, layout.inputH), layout.inputH, w), "\n")
	footer := strings.Join(fitTViewBand(splitTViewFooterLines(clipTextLines(m.tviewFooterPlainText(w, layout.scrollH, hint), layout.footerH)), layout.footerH, w), "\n")

	return tviewFrame{
		Header:     header,
		Transcript: transcript,
		Input:      input,
		Footer:     footer,
	}
}

// assembleTViewFrame renders four fixed bands; only the content band scrolls.
func assembleTViewFrame(m *model) string {
	w := m.layoutWidth()
	h := m.effectiveHeight()
	layout := m.computeTViewBandLayout()
	working := m.isWorking()
	navEx := m.scrollExtrasForNavigation(layout.scrollH)
	hint := m.turns.ScrollHint(layout.scrollH, navEx.prefix, m.tviewScrollSuffix(navEx))

	var frame []string
	frame = append(frame, tviewRegionDivider(w, "header"))
	frame = append(frame, fitTViewBand(splitTViewLines(strings.Join(components.AgentHeaderPlain(m.headerInfo(), w), "\n")), layout.headerH, w)...)

	if m.inDialog() {
		frame = append(frame, tviewRegionDivider(w, "conversation"))
		dlg := splitTViewDialogLines(clipTextLines(m.buildTViewDialogContent(w, working), layout.scrollH))
		frame = append(frame, fitTViewBand(dlg, layout.scrollH, w)...)
		return joinTViewLines(padTViewFrameHeight(frame, h, w))
	}

	frame = append(frame, tviewRegionDivider(w, "conversation"))
	frame = append(frame, m.buildTViewContentBand(layout.scrollH, w)...)

	frame = append(frame, tviewRegionDivider(w, "input"))
	frame = append(frame, fitTViewBand(buildTViewInputBox(m, w, layout.inputH), layout.inputH, w)...)

	frame = append(frame, tviewRegionDivider(w, "footer"))
	footerLines := splitTViewFooterLines(clipTextLines(m.tviewFooterPlainText(w, layout.scrollH, hint), layout.footerH))
	frame = append(frame, fitTViewBand(footerLines, layout.footerH, w)...)

	return joinTViewLines(padTViewFrameHeight(frame, h, w))
}

func padTViewFrameHeight(lines []string, height, width int) []string {
	lines = clipTViewLineWidths(lines, width)
	switch {
	case len(lines) == height:
		return lines
	case len(lines) < height:
		for len(lines) < height {
			lines = append(lines, strings.Repeat(" ", width))
		}
		return lines
	default:
		return lines[:height]
	}
}

func splitTViewLines(block string) []string {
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

func splitTViewFooterLines(block string) []string {
	block = strings.TrimRight(block, "\n")
	if block == "" {
		return nil
	}
	out := strings.Split(block, "\n")
	for i, line := range out {
		if strings.TrimSpace(line) == "" {
			out[i] = ""
			continue
		}
		out[i] = "[#9CA3AF]" + tviewEscape(line) + tviewColorReset()
	}
	return out
}

func splitTViewDialogLines(block string) []string {
	block = strings.TrimRight(block, "\n")
	if block == "" {
		return nil
	}
	out := strings.Split(block, "\n")
	for i, line := range out {
		out[i] = tviewStyleDialogActions(tviewEscape(line))
	}
	return out
}

func tviewStyleDialogActions(line string) string {
	replacements := []struct{ old, keyColor string }{
		{"(Y)", "[#4ADE80](Y)" + tviewColorReset()},
		{"(N)", "[#F87171](N)" + tviewColorReset()},
		{"(A)", "[#60A5FA](A)" + tviewColorReset()},
		{"Enter:", "[#4ADE80]Enter:" + tviewColorReset()},
		{"Esc:", "[#F87171]Esc:" + tviewColorReset()},
	}
	for _, r := range replacements {
		line = strings.ReplaceAll(line, r.old, r.keyColor)
	}
	return line
}

func joinTViewLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n")
}

func tviewRegionDivider(width int, label string) string {
	line := tviewPlainDividerLine(width, label)
	return "[#5EEAD4]" + tviewEscape(line) + tviewColorReset()
}

func tviewPlainDividerLine(width int, label string) string {
	if width < 20 {
		width = 80
	}
	label = strings.TrimSpace(label)
	if label == "" {
		return strings.Repeat("─", width)
	}
	pad := " " + strings.ToUpper(label) + " "
	if len(pad) >= width {
		return strings.Repeat("═", width)
	}
	side := (width - len(pad)) / 2
	extra := width - len(pad) - side*2
	var b strings.Builder
	b.WriteString(strings.Repeat("═", side))
	b.WriteString(pad)
	b.WriteString(strings.Repeat("═", side))
	if extra > 0 {
		b.WriteString(strings.Repeat("═", extra))
	}
	return b.String()
}

func tviewEscape(s string) string {
	return strings.ReplaceAll(s, "[", "[[")
}
