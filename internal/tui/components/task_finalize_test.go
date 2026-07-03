package components

import "testing"

func TestFinalizeTasksOnComplete(t *testing.T) {
	tn := NewTurn(1, "optimize snake")
	tn.SetTasks([]*TaskEntry{
		{ID: "1", Description: "analyze", Status: StatusRunning},
		{ID: "2", Description: "implement", Status: StatusBlocked, DependsOn: []string{"1"}},
		{ID: "3", Description: "verify", Status: StatusBlocked, DependsOn: []string{"2"}},
	})
	tn.FinalizeTasksOnComplete()
	if tn.Tasks[0].Status != StatusSuccess || tn.Tasks[1].Status != StatusSuccess {
		t.Fatalf("expected runnable tasks finalized, got %+v", tn.Tasks)
	}
}

func TestFinalizeTasksOnComplete_PreservesFailedAndSkipped(t *testing.T) {
	tn := NewTurn(1, "optimize")
	tn.SetTasks([]*TaskEntry{
		{ID: "1", Status: StatusFailed},
		{ID: "2", Status: StatusSkipped},
		{ID: "3", Status: StatusBlocked},
	})
	tn.FinalizeTasksOnComplete()
	if tn.Tasks[0].Status != StatusFailed || tn.Tasks[1].Status != StatusSkipped {
		t.Fatalf("failed/skipped must be preserved: %+v", tn.Tasks)
	}
	if tn.Tasks[2].Status != StatusSuccess {
		t.Fatalf("blocked task should become success: %v", tn.Tasks[2].Status)
	}
}

func TestAllTasksSucceeded(t *testing.T) {
	tasks := []*TaskEntry{
		{ID: "1", Status: StatusSuccess},
		{ID: "2", Status: StatusBlocked},
	}
	if AllTasksSucceeded(tasks) {
		t.Fatal("blocked task should not count as all succeeded")
	}
}
