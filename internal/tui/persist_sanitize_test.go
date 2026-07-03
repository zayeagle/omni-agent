package tui

import "testing"

func TestLooksLikeStructuredLog_JSONL(t *testing.T) {
	s := `{"timestamp": "2026-07-03T09:52:00+08:00", "role": "user", "content": "界面不能滚动了"}`
	if !looksLikeStructuredLog(s) {
		t.Fatal("expected JSONL user blob to be filtered")
	}
}

func TestSanitizeTranscriptText_TruncatesLong(t *testing.T) {
	long := stringsRepeat("x", 9000)
	got := sanitizeTranscriptText(long)
	if len([]rune(got)) > 8001 {
		t.Fatalf("sanitized len=%d", len([]rune(got)))
	}
}

func stringsRepeat(s string, n int) string {
	out := make([]byte, 0, len(s)*n)
	for i := 0; i < n; i++ {
		out = append(out, s...)
	}
	return string(out)
}
