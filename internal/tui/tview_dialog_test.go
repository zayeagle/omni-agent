package tui

import (
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/config"
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestTViewStyleDialogActions_HighlightsKeys(t *testing.T) {
	line := "(Y) Approve    (N) Deny    (A) Allow all"
	styled := tviewStyleDialogActions(line)
	for _, key := range []string{"(Y)", "(N)", "(A)"} {
		if !strings.Contains(styled, key) {
			t.Fatalf("missing %s in %q", key, styled)
		}
	}
	if strings.Contains(styled, "[Y]") {
		t.Fatalf("should not use bracket key tags: %q", styled)
	}
}

func TestBuildTViewDialogContent_ConfirmShowsPlainKeys(t *testing.T) {
	m := &model{
		width:              100,
		height:             30,
		cfg:                &config.Config{Model: "test"},
		turns:              components.NewTurnList(8),
		input:              components.NewInputLine(),
		confirming:         true,
		confirmLevel:       "dangerous",
		confirmDescription: "write_file: test.go",
		confirmTimeout:     30,
	}
	out := m.buildTViewDialogContent(100, false)
	for _, want := range []string{"(Y) Approve", "(N) Deny", "(A) Allow all"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}
