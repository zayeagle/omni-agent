package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zayeagle/omnidev-agent/internal/runlog"
)

func newTestRunLogger(t *testing.T) *runlog.Logger {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.log")
	l, err := runlog.NewWritable(path)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func readTestRunLog(t *testing.T, l *runlog.Logger) string {
	t.Helper()
	path := l.Path()
	_ = l.Close()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestLogRunScope_SubAgentPrefix(t *testing.T) {
	logger := newTestRunLogger(t)

	a := New(nil, nil, nil, nil)
	a.SetRunLog(logger)
	a.SetSubAgent(true)
	a.SetActiveSubtaskID("2")
	a.logRun("llm", "turn %s request msgs=%d", "3/50", 12)

	body := readTestRunLog(t, logger)
	if !strings.Contains(body, "[llm] task=2 turn 3/50 request msgs=12") {
		t.Fatalf("expected subtask log prefix, got:\n%s", body)
	}
}

func TestTurnActionLogSummary(t *testing.T) {
	var log turnActionLog
	log.addTool("read_file", "path=index.html", true)
	log.addTool("edit_file", "old_snippet not found", false)
	got := log.summary()
	if !strings.Contains(got, "read_file ok") || !strings.Contains(got, "edit_file FAIL") {
		t.Fatalf("unexpected summary: %q", got)
	}
	if log.toolsOK != 1 || log.toolsFail != 1 {
		t.Fatalf("tool counters: ok=%d fail=%d", log.toolsOK, log.toolsFail)
	}
}

func TestRecordTurnComplete_AccumulatesStats(t *testing.T) {
	logger := newTestRunLogger(t)

	a := New(nil, nil, nil, nil)
	a.SetRunLog(logger)
	a.SetMaxTurns(10)
	a.resetLoopStats()

	var log turnActionLog
	log.addTool("search_code", "query=foo", true)
	a.recordTurnComplete(1, time.Now().Add(-2*time.Second), &log)

	turns, ok, fail := a.LoopStats()
	if turns != 1 || ok != 1 || fail != 0 {
		t.Fatalf("stats: turns=%d ok=%d fail=%d", turns, ok, fail)
	}
	body := readTestRunLog(t, logger)
	if !strings.Contains(body, "[turn] 1/10 duration=") || !strings.Contains(body, "search_code ok") {
		t.Fatalf("expected turn summary line, got:\n%s", body)
	}
}
