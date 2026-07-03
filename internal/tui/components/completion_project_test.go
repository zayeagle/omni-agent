package components

import (
	"strings"
	"testing"
)

func TestCapCompletionLinesPreserveProject_KeepsProjectTail(t *testing.T) {
	tn := NewTurn(1, "x")
	tn.SetCompletion("long summary", "/tmp/snake-game")
	panel := CompletionPanelLayout(tn, 80)
	lines := panel.Lines
	if len(lines) < 4 {
		t.Fatalf("expected full panel, got %d lines", len(lines))
	}
	capped := CapCompletionLinesPreserveProject(lines, 6)
	body := strings.Join(capped, "\n")
	if !strings.Contains(StripANSI(body), completionProjectLocationLabel) {
		t.Fatalf("project section dropped: %q", body)
	}
	if !strings.Contains(StripANSI(body), "/tmp/snake-game") {
		t.Fatalf("project path dropped: %q", body)
	}
}

func TestCompletionScrollLines_FullReportNoTruncation(t *testing.T) {
	tn := NewTurn(1, "x")
	var summary strings.Builder
	summary.WriteString("【最终状态】成功 — 任务已完成\n\n")
	for i := 0; i < 30; i++ {
		summary.WriteString("- optimization item ")
		summary.WriteString(strings.Repeat("x", 20))
		summary.WriteString("\n")
	}
	tn.SetCompletion(summary.String(), "/home/eagle/temp/omnidev-agent/deliverables/snake-game")
	lines := CompletionScrollLines(tn, 100)
	body := StripANSI(strings.Join(lines, "\n"))
	if strings.Contains(body, "F2") || strings.Contains(body, "full report") {
		t.Fatalf("completion must not be truncated: %q", body)
	}
	if !strings.Contains(body, "optimization item") {
		t.Fatalf("summary body missing: %q", body)
	}
	if !strings.Contains(body, "/home/eagle/temp/omnidev-agent/deliverables/snake-game") {
		t.Fatalf("project path missing: %q", body)
	}
}

func TestSplitCompletionProjectSection(t *testing.T) {
	lines := []string{
		"✓ Task completed",
		"",
		completionSectionStyle.Render(completionProjectLocationLabel),
		completionTextStyle.Render("  /tmp/x"),
	}
	head, project := SplitCompletionProjectSection(lines)
	if len(head) != 2 || len(project) != 2 {
		t.Fatalf("head=%d project=%d", len(head), len(project))
	}
}
