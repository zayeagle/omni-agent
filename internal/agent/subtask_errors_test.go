package agent

import (
	"strings"
	"testing"
)

func TestSummarizeSubTaskFailures(t *testing.T) {
	results := []TaskResult{
		{TaskID: "1", Success: false, Error: "expected at least 1 write/edit ops, got 0"},
		{TaskID: "2", Skipped: true, Error: "skipped: task 1 failed"},
	}
	got := SummarizeSubTaskFailures(results)
	if !strings.Contains(got, "sub-task 1:") || !strings.Contains(got, "write/edit") {
		t.Fatalf("unexpected summary:\n%s", got)
	}
	if !strings.Contains(got, "sub-task 2:") {
		t.Fatalf("missing skipped task:\n%s", got)
	}
}

func TestEnrichFailureReason_ReplacesGeneric(t *testing.T) {
	results := []TaskResult{{TaskID: "1", Success: false, Error: "timed out"}}
	got := EnrichFailureReason("one or more sub-tasks failed", results)
	if got == "one or more sub-tasks failed" {
		t.Fatalf("expected enriched reason, got %q", got)
	}
	if !strings.Contains(got, "sub-task 1: timed out") {
		t.Fatalf("unexpected: %q", got)
	}
}
