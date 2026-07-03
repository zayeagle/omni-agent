package components

import "testing"

func TestRenderTodoListRunningShowsProgress(t *testing.T) {
	tasks := []*TaskEntry{
		{ID: "1", Description: "implement game", Status: StatusRunning},
		{ID: "2", Description: "verify", Status: StatusBlocked, DependsOn: []string{"1"}},
	}
	lines := RenderTodoList(tasks, 80, false, "Working · list_dir…", 0)
	if len(lines) == 0 || !containsSubstring(lines[0], "To-dos 1/2") {
		t.Fatalf("running task should show 1/2 progress, got %q", lines[0])
	}
}

func TestRenderTodoListBlockedAndDepends(t *testing.T) {
	tasks := []*TaskEntry{
		{ID: "1", Description: "Setup", Status: StatusSuccess},
		{ID: "2", Description: "Build UI", Status: StatusBlocked, DependsOn: []string{"1"}},
	}
	lines := RenderTodoList(tasks, 80, false, "Working", 0)
	body := joinLines(lines)
	if !containsSubstring(body, "waits on") {
		t.Fatalf("expected dependency hint, got %q", body)
	}
}

func TestRenderTodoListCollapseWhenAllDone(t *testing.T) {
	tasks := []*TaskEntry{
		{ID: "1", Description: "A", Status: StatusSuccess},
		{ID: "2", Description: "B", Status: StatusSuccess},
	}
	lines := RenderTodoList(tasks, 80, true, "Done", 0)
	if len(lines) == 0 || !containsSubstring(lines[0], "all done") {
		t.Fatalf("expected collapsed header, got %v", lines)
	}
}

func TestRecomputeTaskBlocked(t *testing.T) {
	tn := NewTurn(1, "x")
	tn.SetTasks([]*TaskEntry{
		{ID: "1", Description: "first", Status: StatusPending},
		{ID: "2", Description: "second", Status: StatusPending, DependsOn: []string{"1"}},
	})
	if tn.Tasks[1].Status != StatusBlocked {
		t.Fatalf("task 2 should be blocked, got %v", tn.Tasks[1].Status)
	}
	tn.UpdateTaskStatus("1", StatusSuccess, "")
	if tn.Tasks[1].Status != StatusPending {
		t.Fatalf("task 2 should be pending after dep done, got %v", tn.Tasks[1].Status)
	}
}

func TestTodoRunningSpinnerAnimates(t *testing.T) {
	tasks := []*TaskEntry{
		{ID: "1", Description: "work", Status: StatusRunning},
	}
	a := RenderTodoListBox(tasks, 80, 0)
	b := RenderTodoListBox(tasks, 80, 3)
	if a == b {
		t.Fatalf("running task icon should change with spinner frame:\na=%q\nb=%q", a, b)
	}
}

func joinLines(lines []string) string {
	var s string
	for _, l := range lines {
		s += l + "\n"
	}
	return s
}
