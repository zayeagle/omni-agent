package components

import (
	"strings"
	"testing"
)

func TestBuildTurnCompletionFallback_ListsFileChanges(t *testing.T) {
	tn := NewTurn(1, "optimize snake")
	tn.RecordFileChange(FileChange{Path: "deliverables/snake-game/snake.py", Added: 782, Removed: 526})
	summary := BuildTurnCompletionFallback(tn)
	if !strings.Contains(summary, "snake.py") {
		t.Fatalf("expected file path in fallback summary: %q", summary)
	}
	if !strings.Contains(summary, "Changes & optimizations") {
		t.Fatalf("expected changes section: %q", summary)
	}
}

func TestCompletionScrollLines_IncludesSummary(t *testing.T) {
	tn := NewTurn(1, "x")
	tn.SetCompletion("【最终状态】成功 — 任务已完成\n\nChanges & optimizations:\n- tuned snake.py", "/tmp/proj")
	lines := CompletionScrollLines(tn, 80)
	body := strings.Join(lines, "\n")
	if !strings.Contains(body, "Task completed") {
		t.Fatalf("expected header: %q", body)
	}
	if !strings.Contains(body, "Summary") || !strings.Contains(body, "snake.py") {
		t.Fatalf("expected summary body: %q", body)
	}
}
