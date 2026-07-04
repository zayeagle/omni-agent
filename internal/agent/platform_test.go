package agent

import (
	"testing"
)

func TestTaskQueueStoreLifecycle(t *testing.T) {
	dir := t.TempDir()
	q := NewTaskQueueStore(dir)
	if err := q.InitJob("job-1", []string{"1", "2"}); err != nil {
		t.Fatal(err)
	}
	if err := q.UpdateStatus("1", TaskQueueRunning, ""); err != nil {
		t.Fatal(err)
	}
	if err := q.UpdateStatus("1", TaskQueueDone, ""); err != nil {
		t.Fatal(err)
	}
	if err := q.Load(); err != nil {
		t.Fatal(err)
	}
	pending := q.PendingTaskIDs()
	if len(pending) != 1 || pending[0] != "2" {
		t.Fatalf("expected pending task 2, got %v", pending)
	}
	if err := q.Clear(); err != nil {
		t.Fatal(err)
	}
}

func TestTaskQueueRecoverFromWAL(t *testing.T) {
	dir := t.TempDir()
	q1 := NewTaskQueueStore(dir)
	_ = q1.InitJob("job-x", []string{"a"})
	_ = q1.UpdateStatus("a", TaskQueueDone, "")

	q2 := NewTaskQueueStore(dir)
	if err := q2.Load(); err != nil {
		t.Fatal(err)
	}
	if len(q2.PendingTaskIDs()) != 0 {
		t.Fatalf("expected no pending after done, got %v", q2.PendingTaskIDs())
	}
}

func TestDefaultPipelineStages(t *testing.T) {
	stages := defaultPipelineStages()
	if len(stages) != 5 {
		t.Fatalf("expected 5 stages, got %d", len(stages))
	}
	names := map[string]bool{}
	for _, s := range stages {
		names[s.Name()] = true
	}
	for _, want := range []string{"classify", "assess_project", "acceptance", "requirements", "dispatch"} {
		if !names[want] {
			t.Fatalf("missing stage %s", want)
		}
	}
}
