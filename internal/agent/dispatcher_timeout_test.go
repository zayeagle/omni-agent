package agent

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestScaleSubAgentTimeout_Passthrough(t *testing.T) {
	task := Task{ID: "1", Description: "Analyze current snake game codebase"}
	got := scaleSubAgentTimeout(task, 120*time.Second)
	if got != 120*time.Second {
		t.Fatalf("timeout = %s, want 120s passthrough", got)
	}
	got = scaleSubAgentTimeout(task, 0)
	if got != 0 {
		t.Fatalf("timeout = %s, want 0 (unlimited)", got)
	}
}

func TestScaleSubAgentTimeout_ImplementPassthrough(t *testing.T) {
	task := Task{ID: "2", Description: "Implement core game logic optimizations"}
	got := scaleSubAgentTimeout(task, 120*time.Second)
	if got != 120*time.Second {
		t.Fatalf("implement timeout = %s, want 120s", got)
	}
}

func TestFormatSubAgentTimeoutError(t *testing.T) {
	msg := formatSubAgentTimeoutError(context.DeadlineExceeded, 2*time.Minute)
	if !strings.Contains(msg, "timed out") || !strings.Contains(msg, "sub_agent_timeout") {
		t.Fatalf("unexpected timeout message: %q", msg)
	}
}

func TestAuditSubTaskResults_SkippedFails(t *testing.T) {
	results := []TaskResult{
		{TaskID: "1", Success: true},
		{TaskID: "2", Skipped: true, Error: "skipped"},
	}
	if auditSubTaskResults(results, 2) {
		t.Fatal("skipped sub-task should fail audit")
	}
}
