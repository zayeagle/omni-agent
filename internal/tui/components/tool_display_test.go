package components

import (
	"strings"
	"testing"
)

func TestSummarizeToolError_ShortUIWithLogHint(t *testing.T) {
	err := "BLOCKED: missing required argument(s) [path content] for write_file\nHint: output hit max_tokens"
	got := SummarizeToolError("write_file", err)
	if strings.Contains(got, "Hint:") {
		t.Fatalf("UI must not show hint lines: %q", got)
	}
	if !strings.Contains(got, "missing required") {
		t.Fatalf("expected blocked reason: %q", got)
	}
	if !strings.Contains(got, "详见运行日志") {
		t.Fatalf("expected log hint: %q", got)
	}
}

func TestSummarizeToolError_EditFileMismatch(t *testing.T) {
	err := "old_snippet not found in file\nHint: read_file once without offset"
	got := SummarizeToolError("edit_file", err)
	if !strings.Contains(got, "old_snippet not found") {
		t.Fatalf("got %q", got)
	}
}
