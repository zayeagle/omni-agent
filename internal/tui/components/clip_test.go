package components

import "testing"

func TestClipDisplayLine(t *testing.T) {
	long := "timestamp\": \"2026-07-03T09:52:00+08:00\", \"role\": \"user\", \"content\": \"界面不能滚动了\""
	got := ClipDisplayLine(long, 40)
	if len(got) == 0 {
		t.Fatal("expected clipped line")
	}
}
