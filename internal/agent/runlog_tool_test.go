package agent

import (
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/runlog"
)

func TestLogToolFailure_WritesFullError(t *testing.T) {
	path := t.TempDir() + "/run.log"
	l, err := runlog.NewWritable(path)
	if err != nil {
		t.Fatal(err)
	}
	a := &Agent{runLog: l}
	errText := "old_snippet not found\nHint: read_file path once"
	a.logToolFailure("tool", "edit_file", map[string]interface{}{"path": "snake.py"}, errText)
	_ = l.Close()

	body := readTestRunLog(t, l)
	if !strings.Contains(body, "old_snippet not found") {
		t.Fatalf("full error missing: %s", body)
	}
	if !strings.Contains(body, "Hint: read_file") {
		t.Fatalf("hint should be in log: %s", body)
	}
}

func TestSummarizeToolErrorForTurnLog_StripsBlockedPrefix(t *testing.T) {
	got := summarizeToolErrorForTurnLog("BLOCKED: missing path")
	if strings.Contains(got, "BLOCKED:") {
		t.Fatalf("turn log summary should strip prefix: %q", got)
	}
}
