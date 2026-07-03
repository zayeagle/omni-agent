package tui

import (
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

// tviewCompletionSections splits the completion report into scrollable body and pinned footer.
func tviewCompletionSections(t *components.Turn, width int) (body, pin []string) {
	if t == nil || t.IsChatMode() || !t.ShouldShowCompletionPanel() {
		return nil, nil
	}
	if width < 20 {
		width = 60
	}
	inner := width - 4
	if inner < 20 {
		inner = 20
	}

	kind := resolveTViewCompletionKind(t)
	switch kind {
	case completionIncomplete:
		body = append(body, tviewMarkdownLabel+tviewMarkdownBold+"○ Task incomplete"+tviewColorReset())
	default:
		body = append(body, tviewMarkdownOK+tviewMarkdownBold+"✓ Task completed"+tviewColorReset())
	}
	body = append(body, "")

	if detail := strings.TrimSpace(t.AcceptanceDetailText()); detail != "" {
		body = append(body, tviewMarkdownLabel+tviewMarkdownBold+"Acceptance results"+tviewColorReset())
		body = append(body, renderTViewMarkdownBlock(detail, inner)...)
		body = append(body, "")
	}

	if reason := strings.TrimSpace(t.FailureReasonText()); reason != "" && !components.IsIterationLimitReason(reason) {
		body = append(body, tviewMarkdownLabel+tviewMarkdownBold+"Failure reason"+tviewColorReset())
		body = append(body, renderTViewMarkdownBlock(reason, inner)...)
		body = append(body, "")
	}

	if summary := strings.TrimSpace(t.CompletionText()); summary != "" {
		body = append(body, tviewMarkdownLabel+tviewMarkdownBold+"Summary"+tviewColorReset())
		body = append(body, renderTViewMarkdownBlock(summary, inner)...)
		body = append(body, "")
	}

	hasSummary := strings.TrimSpace(t.CompletionText()) != ""
	hasFiles := len(t.FileChanges()) > 0
	hasProject := strings.TrimSpace(t.ProjectDirText()) != ""
	appendTViewCompletionDividerBetween(&pin, hasSummary || len(body) > 0, hasFiles)
	if hasFiles {
		pin = append(pin, tviewMarkdownLabel+tviewMarkdownBold+"Files changed"+tviewColorReset())
		pin = append(pin, tviewFileChangeLines(t, width)...)
		pin = append(pin, "")
	}
	appendTViewCompletionDividerBetween(&pin, hasFiles, hasProject)
	if project := tviewProjectLocationLines(t, inner); len(project) > 0 {
		pin = append(pin, project...)
	}
	return body, pin
}

func tviewCompletionScrollLines(t *components.Turn, width int) []string {
	body, pin := tviewCompletionSections(t, width)
	if len(body) == 0 && len(pin) == 0 {
		return nil
	}
	out := append([]string(nil), body...)
	return append(out, pin...)
}

func appendTViewCompletionDividerBetween(lines *[]string, prevSection, nextSection bool) {
	if prevSection && nextSection {
		*lines = append(*lines, tviewMarkdownLabel+components.CompletionSectionDivider+tviewColorReset())
	}
}

func tviewFileChangeLines(t *components.Turn, width int) []string {
	if t == nil || len(t.FileChanges()) == 0 {
		return nil
	}
	cw := width - 2
	if cw < 20 {
		cw = 20
	}
	var lines []string
	for _, plain := range components.FileChangeSectionPlainLines(t, cw) {
		lines = append(lines, tviewMarkdownBody+tviewEscape(plain)+tviewColorReset())
	}
	return lines
}

type tviewCompletionKind int

const (
	completionSuccess tviewCompletionKind = iota
	completionIncomplete
)

func resolveTViewCompletionKind(t *components.Turn) tviewCompletionKind {
	if t == nil || !t.CompletionFailed() {
		if t != nil && t.AcceptanceTotalN() > 0 && !t.AcceptancePassed() {
			return completionIncomplete
		}
		return completionSuccess
	}
	if components.IsIterationLimitReason(t.FailureReasonText()) {
		return completionSuccess
	}
	return completionIncomplete
}

func tviewProjectLocationLines(t *components.Turn, inner int) []string {
	dir := strings.TrimSpace(t.ProjectDirText())
	if dir == "" {
		return nil
	}
	var lines []string
	lines = append(lines, tviewMarkdownLabel+tviewMarkdownBold+components.CompletionProjectLocationLabel()+tviewColorReset())
	for _, wl := range components.WrapDisplayWidth(dir, inner) {
		lines = append(lines, tviewMarkdownBody+"  "+tviewEscape(wl)+tviewColorReset())
	}
	lines = append(lines, "")
	return lines
}
