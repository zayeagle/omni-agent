package components

import (
	"strings"
	"testing"
)

func TestSanitizeTerminalTableLine_ConvertsRow(t *testing.T) {
	got := SanitizeTerminalTableLine("| 3-2-1 Countdown | Visual countdown before start |")
	if strings.Contains(got, "|") {
		t.Fatalf("pipes should be removed: %q", got)
	}
	if !strings.Contains(got, "3-2-1 Countdown") || !strings.Contains(got, "Visual countdown") {
		t.Fatalf("cells missing: %q", got)
	}
}

func TestSanitizeTerminalTableLine_DropsSeparator(t *testing.T) {
	if SanitizeTerminalTableLine("|---|---|") != "" {
		t.Fatal("separator row should be dropped")
	}
}

func TestSanitizeTerminalTableLine_PreservesPlainText(t *testing.T) {
	line := "hello world"
	if SanitizeTerminalTableLine(line) != line {
		t.Fatalf("plain line changed: %q", line)
	}
}
