package observability

import (
	"os"
	"testing"
)

func TestAuditLoggerWritesJSONL(t *testing.T) {
	dir := t.TempDir()
	l, err := NewAuditLogger(dir, "sess-1")
	if err != nil {
		t.Fatal(err)
	}
	l.ToolCall("1", "read_file", "ok", "path=main.go")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 audit file, got %d", len(entries))
	}
}

func TestTracerAndMetrics(t *testing.T) {
	dir := t.TempDir()
	audit, err := NewAuditLogger(dir, "sess-1")
	if err != nil {
		t.Fatal(err)
	}
	metrics := NewMetrics()
	tr := NewTracer(audit, metrics)
	span := tr.Start("classify")
	span.EndSpan(nil)
	if metrics.Snapshot()["span_end_classify"] != 1 {
		t.Fatalf("expected span counter, got %v", metrics.Snapshot())
	}
}
