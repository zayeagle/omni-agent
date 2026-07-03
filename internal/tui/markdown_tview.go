package tui

import (
	"strings"

	"github.com/mattn/go-runewidth"
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

const (
	tviewMarkdownBold  = "[::b]"
	tviewMarkdownCode  = "[#7DD3FC]"
	tviewMarkdownBlock = "[#A5F3FC]"
	tviewMarkdownLabel = "[#A1A1AA]"
	tviewMarkdownOK    = "[#34D399]"
	tviewMarkdownBody  = "[#D1FAE5]"
)

func renderTViewMarkdownBlock(text string, inner int) []string {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	var rows []string
	for _, block := range components.ParseMarkdownBlocks(text) {
		switch block.Kind {
		case components.MarkdownCode:
			for _, line := range block.Lines {
				line = strings.TrimRight(line, " \t")
				if line == "" {
					rows = append(rows, "")
					continue
				}
				for _, wl := range components.WrapDisplayWidth("  "+line, inner) {
					rows = append(rows, tviewMarkdownBlock+tviewEscape(wl)+tviewColorReset())
				}
			}
		default:
			for _, line := range block.Lines {
				line = strings.TrimRight(line, " \t")
				line = components.SanitizeTerminalTableLine(line)
				if line == "" {
					continue
				}
				line = stripMarkdownHeading(line)
				rows = append(rows, renderTViewMarkdownLine(line, inner)...)
			}
		}
	}
	return rows
}

func stripMarkdownHeading(line string) string {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "#") {
		return line
	}
	var b strings.Builder
	inPrefix := true
	for _, r := range trimmed {
		if inPrefix && (r == '#' || r == ' ') {
			continue
		}
		inPrefix = false
		b.WriteRune(r)
	}
	if s := strings.TrimSpace(b.String()); s != "" {
		return s
	}
	return line
}

func renderTViewMarkdownLine(line string, inner int) []string {
	plain := components.InlinePlainText(line)
	if runewidth.StringWidth(plain) <= inner {
		return []string{renderTViewInlineRuns(components.ParseInlineRuns(line))}
	}
	var rows []string
	for _, wl := range components.WrapDisplayWidth(plain, inner) {
		rows = append(rows, tviewMarkdownBody+tviewEscape(wl)+tviewColorReset())
	}
	return rows
}

func renderTViewInlineRuns(runs []components.StyledRun) string {
	if len(runs) == 0 {
		return ""
	}
	var b strings.Builder
	for _, r := range runs {
		text := tviewEscape(r.Text)
		switch {
		case r.Code:
			b.WriteString(tviewMarkdownCode)
			b.WriteString(text)
			b.WriteString(tviewColorReset())
		case r.Bold:
			b.WriteString(tviewMarkdownBold)
			b.WriteString(text)
			b.WriteString(tviewColorReset())
		default:
			b.WriteString(tviewMarkdownBody)
			b.WriteString(text)
			b.WriteString(tviewColorReset())
		}
	}
	return b.String()
}
