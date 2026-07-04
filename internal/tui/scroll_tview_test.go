package tui

import (
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestScrollExtras_RunningTasksNoCompletionTail(t *testing.T) {
	setActiveBackend(BackendTView)
	m := &model{
		width: 100, height: 30,
		turns: components.NewTurnList(8),
		input: components.NewInputLine(),
	}
	m.turns.AddTurn(1, "fix snake")
	turn := m.turns.LastTurn()
	turn.SetTasks([]*components.TaskEntry{
		{ID: "1", Description: "implement", Status: components.StatusRunning},
		{ID: "2", Description: "verify", Status: components.StatusPending},
	})
	turn.SetActive(true)

	ex := m.scrollExtras()
	if len(ex.tviewCompletionPin) > 0 || len(ex.tviewCompletionBody) > 0 {
		t.Fatalf("running tasks must not render completion tail: body=%q pin=%q", ex.tviewCompletionBody, ex.tviewCompletionPin)
	}
	joined := strings.Join(m.tviewPinnedTail(ex), "\n")
	if strings.Contains(joined, "Task completed") {
		t.Fatalf("must not show completion during task run:\n%s", joined)
	}
	if !strings.Contains(joined, "To-dos") {
		t.Fatalf("task panel should remain pinned:\n%s", joined)
	}
	if len(m.tviewScrollSuffix(ex)) > 0 {
		t.Fatalf("running tasks must not be in scroll suffix:\n%s", m.tviewScrollSuffix(ex))
	}
}

func TestBuildTViewContentBand_PinsTaskPanelWhileScrolling(t *testing.T) {
	setActiveBackend(BackendTView)
	m := &model{
		width: 100, height: 30,
		turns: components.NewTurnList(8),
		input: components.NewInputLine(),
	}
	turn := m.turns.AddTurn(1, "fix snake")
	for i := 0; i < 40; i++ {
		turn.AddStatusLine(strings.Repeat("log line ", 8) + string(rune('a'+i%26)))
	}
	turn.SetTasks([]*components.TaskEntry{
		{ID: "1", Description: "implement snake.py", Status: components.StatusRunning},
	})
	turn.SetActive(true)

	layout := m.computeTViewBandLayout()
	ex := m.scrollExtras()
	if !m.tviewPinsTail(ex, layout.scrollH) {
		t.Fatal("expected task tail to pin")
	}

	m.turns.ScrollUp(10, m.scrollViewportHeightForNavigation(), nil, nil)
	band := m.buildTViewContentBand(layout.scrollH, m.layoutWidth())
	plain := stripTViewTags(strings.Join(band, "\n"))
	if !strings.Contains(plain, "To-dos") {
		t.Fatalf("task panel should stay pinned after scroll:\n%s", plain)
	}
	if strings.Contains(plain, "Task completed") {
		t.Fatalf("must not show completion while running:\n%s", plain)
	}
}

func TestBuildTViewContentBand_FlattensTodoBoxAndKeepsAllTailRows(t *testing.T) {
	setActiveBackend(BackendTView)
	m := &model{
		width: 100, height: 35,
		turns: components.NewTurnList(8),
		input: components.NewInputLine(),
	}
	turn := m.turns.AddTurn(1, "fix snake")
	turn.SetTasks([]*components.TaskEntry{
		{ID: "1", Description: "implement snake.py", Status: components.StatusRunning},
		{ID: "2", Description: "verify compileall", Status: components.StatusPending},
	})
	turn.RecordFileChange(components.FileChange{Path: "deliverables/snake-game/snake.py", Added: 50, Removed: 10})
	turn.SetCompletion("done with optimizations", "/tmp/snake-game")
	turn.MarkDone()

	layout := m.computeTViewBandLayout()
	band := m.buildTViewContentBand(layout.scrollH, m.layoutWidth())
	if len(band) != layout.scrollH {
		t.Fatalf("band rows=%d want scrollH=%d", len(band), layout.scrollH)
	}
	plain := stripTViewTags(strings.Join(band, "\n"))
	for _, want := range []string{"Summary", "Files changed", "snake.py", "+50", "Project location", "/tmp/snake-game"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("missing %q in:\n%s", want, plain)
		}
	}
}

func TestShouldShowCompletionPanel_NotDuringActiveTasks(t *testing.T) {
	tn := components.NewTurn(1, "x")
	tn.SetTasks([]*components.TaskEntry{{ID: "1", Description: "work", Status: components.StatusRunning}})
	if tn.ShouldShowCompletionPanel() {
		t.Fatal("active tasks alone must not open completion panel")
	}
}

func TestBuildTViewContentBand_NoDuplicateTodosOnError(t *testing.T) {
	setActiveBackend(BackendTView)
	m := &model{
		width: 100, height: 30,
		turns: components.NewTurnList(8),
		input: components.NewInputLine(),
	}
	turn := m.turns.AddTurn(1, "continue previous")
	turn.SetTasks([]*components.TaskEntry{
		{ID: "1", Description: "Finish snake", Status: components.StatusRunning},
		{ID: "2", Description: "verify", Status: components.StatusPending},
	})
	turn.MarkError("LLM error: openai 400")

	layout := m.computeTViewBandLayout()
	band := m.buildTViewContentBand(layout.scrollH, m.layoutWidth())
	plain := stripTViewTags(strings.Join(band, "\n"))
	if strings.Count(plain, "To-dos") != 1 {
		t.Fatalf("expected exactly one To-dos block, got:\n%s", plain)
	}
}

func TestBuildTViewContentBand_TasksPinnedAfterCompletionWhenScrolled(t *testing.T) {
	setActiveBackend(BackendTView)
	m := &model{
		width: 100, height: 28,
		turns: components.NewTurnList(8),
		input: components.NewInputLine(),
	}
	turn := m.turns.AddTurn(1, "calculator")
	for i := 0; i < 40; i++ {
		turn.AddStatusLine("log " + strings.Repeat("x", 50))
	}
	turn.SetTasks([]*components.TaskEntry{
		{ID: "1", Description: "implement calculator", Status: components.StatusRunning},
		{ID: "2", Description: "verify build", Status: components.StatusPending},
	})
	turn.SetCompletionReport("", "E:\\temp-agent\\deliverables\\calculator", "Action required checklist", false, 0, 0, true, "iteration limit reached")
	turn.MarkError("iteration limit reached")

	layout := m.computeTViewBandLayout()
	ex := m.scrollExtras()
	navEx := m.scrollExtrasForNavigation(layout.scrollH)
	m.turns.ScrollUp(50, m.scrollViewportHeightForNavigation(), navEx.prefix, m.tviewScrollSuffix(navEx))

	band := m.buildTViewContentBand(layout.scrollH, m.layoutWidth())
	plain := stripTViewTags(strings.Join(band, "\n"))
	if strings.Count(plain, "To-dos") != 1 {
		t.Fatalf("expected one To-dos block after scroll, got:\n%s", plain)
	}
	for _, want := range []string{"To-dos", "implement calculator", "Project location", "calculator"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("missing %q after scroll:\n%s", want, plain)
		}
	}
	_ = ex
}
