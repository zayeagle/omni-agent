package components

import "testing"

func TestStripANSI_ModeSwitchSequences(t *testing.T) {
	raw := "\x1b[?1049h\x1b(B\x1b[?7h\x1b[?1l错误：无法初始化"
	got := StripANSI(raw)
	if got != "错误：无法初始化" {
		t.Fatalf("StripANSI = %q", got)
	}
}
