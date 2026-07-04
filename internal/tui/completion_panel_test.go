package tui

import (
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestCompletionPanelInsideScrollSuffix(t *testing.T) {
	m := &model{width: 100, height: 30, turns: components.NewTurnList(8)}
	m.turns.AddTurn(1, "build snake")
	m.turns.LastTurn().SetCompletionAcceptance(
		"Changes done.",
		"/tmp/proj",
		"build OK",
		true, 2, 2,
	)

	ex := m.scrollExtras()
	joined := strings.Join(m.tviewScrollSuffix(ex), "\n")
	if !strings.Contains(joined, "Task completed") {
		t.Fatalf("completion log should be in scroll suffix, got:\n%s", joined)
	}
	if !strings.Contains(joined, "Summary") || !strings.Contains(joined, "Changes done") {
		t.Fatalf("completion summary should be in scroll suffix, got:\n%s", joined)
	}
	if strings.Contains(joined, "Completed sub-tasks") {
		t.Fatalf("scroll suffix must not duplicate task list:\n%s", joined)
	}
}

func TestTaskPanelAndCompletionLogNoDuplicateTasks(t *testing.T) {
	setActiveBackend(BackendTView)
	m := &model{width: 100, height: 30, turns: components.NewTurnList(8), input: components.NewInputLine()}
	m.turns.AddTurn(1, "build snake")
	turn := m.turns.LastTurn()
	turn.Tasks = []*components.TaskEntry{
		{ID: "1", Description: "implement", Status: components.StatusRunning},
		{ID: "2", Description: "verify", Status: components.StatusBlocked},
	}
	turn.SetCompletionReport("", "", "", false, 0, 2, true, "incomplete")

	layout := m.computeTViewBandLayout()
	band := m.buildTViewContentBand(layout.scrollH, m.layoutWidth())
	plain := stripTViewTags(strings.Join(band, "\n"))
	if strings.Count(plain, "To-dos") != 1 {
		t.Fatalf("expected exactly one To-dos block, got:\n%s", plain)
	}
	if !strings.Contains(plain, "Task incomplete") {
		t.Fatalf("expected incomplete log, got:\n%s", plain)
	}
}

func TestTaskPanelInsideScrollSuffixWhileRunning(t *testing.T) {
	m := &model{width: 100, height: 30, turns: components.NewTurnList(8)}
	m.turns.AddTurn(1, "build snake")
	turn := m.turns.LastTurn()
	turn.Tasks = []*components.TaskEntry{
		{ID: "1", Description: "analyze code", Status: components.StatusRunning},
	}

	ex := m.scrollExtras()
	joined := strings.Join(ex.suffix, "\n")
	if !strings.Contains(joined, "To-dos") {
		t.Fatalf("task panel should be in scroll suffix, got:\n%s", joined)
	}
}

func TestUnifiedScrollRegionHeightIgnoresCompletionPanel(t *testing.T) {
	m := &model{
		width: 100, height: 30,
		turns: components.NewTurnList(8),
	}
	m.turns.AddTurn(1, "build snake")
	var huge strings.Builder
	for i := 0; i < 200; i++ {
		huge.WriteString("optimization line with enough text to wrap sometimes\n")
	}
	m.turns.LastTurn().SetCompletionAcceptance(
		huge.String(),
		"/tmp/proj",
		"0/3 acceptance criteria met\nmore detail\n",
		false, 0, 3,
	)

	if m.completionPanelLineCount() != 0 {
		t.Fatal("completion panel must not reserve fixed layout lines")
	}
	ex := m.scrollExtras()
	full := m.turns.CombinedLines(ex.prefix, m.tviewScrollSuffix(ex))
	joined := strings.Join(full, "\n")
	if !strings.Contains(joined, "Task completed") && !strings.Contains(joined, "Task incomplete") {
		t.Fatal("expected completion report in scroll buffer")
	}
	if !strings.Contains(joined, "Summary") {
		t.Fatal("expected summary section in scroll buffer")
	}
}
