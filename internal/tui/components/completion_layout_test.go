package components

import (
	"strings"
	"testing"
)

func TestCompletionPanelLayout_NoDuplicateTasks(t *testing.T) {
	tn := NewTurn(1, "build snake")
	tn.SetTasks([]*TaskEntry{
		{ID: "1", Description: "backend", Status: StatusSuccess},
		{ID: "2", Description: "frontend", Status: StatusSuccess},
	})
	tn.SetCompletion("done", "/tmp/proj")
	panel := CompletionPanelLayout(tn, 80)
	body := strings.Join(panel.Lines, "\n")
	if strings.Contains(body, "Completed sub-tasks") {
		t.Fatalf("completion panel must not repeat task list:\n%s", body)
	}
}

func TestCompletionLogLines(t *testing.T) {
	done := NewTurn(1, "x")
	done.SetCompletion("Changes done.\nNext: test locally.", "/tmp")
	lines := CompletionLogLines(done)
	body := strings.Join(lines, "\n")
	if len(lines) == 0 || !strings.Contains(body, "Task completed") {
		t.Fatalf("want completed log, got %v", lines)
	}
	if !strings.Contains(body, "Summary") || !strings.Contains(body, "Changes done") {
		t.Fatalf("want summary in completion log, got:\n%s", body)
	}

	fail := NewTurn(2, "x")
	fail.SetCompletionReport("", "", "", false, 0, 0, true, "err")
	lines = CompletionLogLines(fail)
	if len(lines) == 0 || !strings.Contains(lines[0], "Task incomplete") {
		t.Fatalf("want incomplete log, got %v", lines)
	}

	partial := NewTurn(3, "x")
	partial.SetTasks([]*TaskEntry{
		{ID: "1", Description: "backend", Status: StatusSuccess},
		{ID: "2", Description: "frontend", Status: StatusSuccess},
	})
	partial.SetCompletionReport("", "", "", false, 0, 0, true, "task iteration limit (20)")
	lines = CompletionLogLines(partial)
	if len(lines) == 0 || !strings.Contains(lines[0], "Task completed") {
		t.Fatalf("iteration limit should show completed log, got %v", lines)
	}
	if strings.Contains(strings.Join(lines, "\n"), "iteration limit") {
		t.Fatalf("iteration limit reason should not appear in completion log, got %v", lines)
	}
}

func TestTaskPanelLines_StillVisibleAfterCompletion(t *testing.T) {
	tn := NewTurn(1, "x")
	tn.SetTasks([]*TaskEntry{{ID: "1", Description: "work", Status: StatusSuccess}})
	tn.SetCompletion("done", "/tmp")
	lines := TaskPanelLines(tn, 80, "Working", 0)
	if len(lines) == 0 {
		t.Fatal("task panel should remain visible after completion")
	}
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "To-dos") {
		t.Fatalf("expected To-dos header, got:\n%s", joined)
	}
}
