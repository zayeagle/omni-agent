package components

import (
	"strings"
	"testing"
)

func TestConfirmDialogPlain_ShowsKeyHints(t *testing.T) {
	d := ConfirmDialogPlain(100, "dangerous", "write_file: test.go", "+ main\n", 30)
	for _, want := range []string{"(Y) Approve", "(N) Deny", "(A) Allow all", "auto-deny in 30s"} {
		if !strings.Contains(d, want) {
			t.Fatalf("missing %q in dialog:\n%s", want, d)
		}
	}
}

func TestPlanConfirmDialogPlain_ShowsKeyHints(t *testing.T) {
	d := PlanConfirmDialogPlain(80, 3)
	for _, want := range []string{"Enter: Execute", "Esc: Cancel"} {
		if !strings.Contains(d, want) {
			t.Fatalf("missing %q in dialog:\n%s", want, d)
		}
	}
}
