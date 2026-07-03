package tui

import (
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestRenderTViewMarkdownBlock_BoldAndCode(t *testing.T) {
	lines := renderTViewMarkdownBlock("**Screen Shake** | `python`", 80)
	body := strings.Join(lines, "\n")
	if strings.Contains(body, "**") || strings.Contains(body, "`") {
		t.Fatalf("raw markdown leaked: %q", body)
	}
	if !strings.Contains(body, "[::b]") || !strings.Contains(body, "Screen Shake") {
		t.Fatalf("expected bold tag: %q", body)
	}
	if !strings.Contains(body, "[#7DD3FC]") || !strings.Contains(body, "python") {
		t.Fatalf("expected code color: %q", body)
	}
}

func TestTViewCompletionScrollLines_NoFenceMarkers(t *testing.T) {
	tn := components.NewTurn(1, "x")
	tn.SetCompletion("**Features**\n```bash\npython snake.py\n```", "/tmp/proj")
	lines := tviewCompletionScrollLines(tn, 100)
	body := strings.Join(lines, "\n")
	if strings.Contains(body, "```") {
		t.Fatalf("completion should not show fences: %q", body)
	}
	if !strings.Contains(body, "python snake.py") {
		t.Fatalf("code line missing: %q", body)
	}
	if !strings.Contains(body, "Project location") || !strings.Contains(body, "/tmp/proj") {
		t.Fatalf("project location missing: %q", body)
	}
}

func TestTViewCompletionScrollLines_FilesChangedAndDividers(t *testing.T) {
	tn := components.NewTurn(1, "x")
	tn.RecordFileChange(components.FileChange{Path: "deliverables/snake-game/snake.py", Added: 10, Removed: 2})
	tn.SetCompletion("All optimizations applied.", "/tmp/proj")
	lines := tviewCompletionScrollLines(tn, 100)
	body := strings.Join(lines, "\n")
	if !strings.Contains(body, components.CompletionSectionDivider) {
		t.Fatalf("divider missing: %q", body)
	}
	if !strings.Contains(body, "Files changed") || !strings.Contains(body, "snake.py") {
		t.Fatalf("files section missing: %q", body)
	}
	if !strings.Contains(body, "+10") || !strings.Contains(body, "-2") {
		t.Fatalf("line stats missing: %q", body)
	}
}

func TestTViewCompletionScrollLines_NoTablePipes(t *testing.T) {
	tn := components.NewTurn(1, "x")
	tn.SetCompletion("| Feature | Detail |\n|---|---|\n| Countdown | 3-2-1 before start |", "/tmp/proj")
	lines := tviewCompletionScrollLines(tn, 100)
	body := strings.Join(lines, "\n")
	if strings.Contains(body, "|") {
		t.Fatalf("table pipes should be sanitized: %q", body)
	}
	if !strings.Contains(body, "Countdown") {
		t.Fatalf("table content missing: %q", body)
	}
}

func TestTViewCompletionScrollLines_NoTruncation(t *testing.T) {
	tn := components.NewTurn(1, "x")
	var summary strings.Builder
	for i := 0; i < 40; i++ {
		summary.WriteString("- item ")
		summary.WriteString(strings.Repeat("y", 30))
		summary.WriteString("\n")
	}
	tn.SetCompletion(summary.String(), "/tmp/long/path/snake-game")
	lines := tviewCompletionScrollLines(tn, 100)
	body := strings.Join(lines, "\n")
	if strings.Contains(body, "full report") {
		t.Fatalf("must not truncate completion: %q", body)
	}
	if !strings.Contains(body, "/tmp/long/path/snake-game") {
		t.Fatalf("project path missing: %q", body)
	}
}

func TestBuildTViewScrollTranscript_PreservesCompletionTags(t *testing.T) {
	setActiveBackend(BackendTView)
	m := &model{
		width: 120, height: 40,
		turns: components.NewTurnList(8),
		input: components.NewInputLine(),
	}
	m.turns.AddTurn(1, "hello")
	m.turns.LastTurn().SetCompletion("**Done**", "/tmp")
	ex := m.scrollExtras()
	text := m.buildTViewScrollTranscript(20, ex)
	if strings.Contains(text, "**") {
		t.Fatalf("markdown should be rendered, not raw: %q", text)
	}
	if strings.Contains(text, "[[") {
		t.Fatalf("completion tags must not be double-escaped: %q", text)
	}
	if !strings.Contains(text, "[::b]") {
		t.Fatalf("expected tview bold in completion tail: %q", text)
	}
}

func TestAssembleTViewFrame_CompletionWithoutBracketArtifacts(t *testing.T) {
	setActiveBackend(BackendTView)
	m := &model{
		width: 120, height: 40,
		turns: components.NewTurnList(8),
		input: components.NewInputLine(),
	}
	m.turns.AddTurn(1, "build snake")
	m.turns.LastTurn().SetCompletion("**Features**\n### Snake Game\n```bash\npython snake.py\n```", "/tmp/proj")
	frame := assembleTViewFrame(m)
	plain := stripTViewTags(frame)
	if strings.Contains(frame, "[[") {
		t.Fatalf("frame must not double-escape brackets: %q", plain)
	}
	if !strings.Contains(plain, "Task completed") || !strings.Contains(plain, "Project location") {
		t.Fatalf("completion sections missing: %q", plain)
	}
	if strings.Contains(plain, "###") {
		t.Fatalf("markdown heading should be stripped: %q", plain)
	}
}

func TestAssembleTViewFrame_PinnedCompletionShowsFullSummaryAndPath(t *testing.T) {
	setActiveBackend(BackendTView)
	m := &model{
		width: 120, height: 40,
		turns: components.NewTurnList(8),
		input: components.NewInputLine(),
	}
	m.turns.AddTurn(1, "build snake")
	var summary strings.Builder
	summary.WriteString("【最终状态】成功 — 任务已完成\n\n")
	for i := 0; i < 25; i++ {
		summary.WriteString("- optimization ")
		summary.WriteString(strings.Repeat("z", 25))
		summary.WriteString("\n")
	}
	projectDir := "/home/eagle/temp/omnidev-agent/deliverables/snake-game"
	m.turns.LastTurn().SetCompletion(summary.String(), projectDir)
	frame := assembleTViewFrame(m)
	plain := stripTViewTags(frame)
	if strings.Contains(plain, "full report") {
		t.Fatalf("completion must not be truncated: %q", plain)
	}
	if !strings.Contains(plain, projectDir) {
		t.Fatalf("project path missing from frame: %q", plain)
	}
	if !strings.Contains(plain, "optimization") {
		t.Fatalf("summary body missing from frame: %q", plain)
	}
}
