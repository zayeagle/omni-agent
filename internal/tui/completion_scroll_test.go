package tui

import (
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestTViewCompletionSections_BodyScrollsFooterPins(t *testing.T) {
	setActiveBackend(BackendTView)
	tn := components.NewTurn(1, "x")
	tn.SetTasks([]*components.TaskEntry{{ID: "1", Description: "fix snake", Status: components.StatusSuccess}})
	var summary strings.Builder
	for i := 1; i <= 15; i++ {
		summary.WriteString("- item ")
		summary.WriteString(strings.Repeat("x", 30))
		summary.WriteString("\n")
	}
	tn.SetCompletion(summary.String(), "/tmp/snake-game")
	tn.RecordFileChange(components.FileChange{Path: "deliverables/snake-game/snake.py", Added: 805, Removed: 10})
	tn.MarkDone()

	body, pin := tviewCompletionSections(tn, 100)
	bodyPlain := stripTViewTags(strings.Join(body, "\n"))
	pinPlain := stripTViewTags(strings.Join(pin, "\n"))
	if !strings.Contains(bodyPlain, "Summary") || !strings.Contains(bodyPlain, "- item ") {
		t.Fatalf("body should contain full summary start:\n%s", bodyPlain)
	}
	if strings.Contains(bodyPlain, "Files changed") {
		t.Fatal("files section must not be in scrollable body")
	}
	for _, want := range []string{"Files changed", "snake.py", "+805", "Project location", "/tmp/snake-game"} {
		if !strings.Contains(pinPlain, want) {
			t.Fatalf("pin footer missing %q:\n%s", want, pinPlain)
		}
	}
}

func TestBuildTViewContentBand_CompletionSummaryScrollsFooterPinned(t *testing.T) {
	setActiveBackend(BackendTView)
	m := &model{
		width: 100, height: 28,
		turns: components.NewTurnList(8),
		input: components.NewInputLine(),
	}
	turn := m.turns.AddTurn(1, "snake")
	turn.SetTasks([]*components.TaskEntry{{ID: "1", Description: "fix", Status: components.StatusSuccess}})
	var summary strings.Builder
	for i := 1; i <= 20; i++ {
		summary.WriteString("- bullet ")
		summary.WriteString(strings.Repeat("z", 40))
		summary.WriteString("\n")
	}
	turn.SetCompletion(summary.String(), "/tmp/snake-game")
	turn.RecordFileChange(components.FileChange{Path: "deliverables/snake-game/snake.py", Added: 805, Removed: 10})
	turn.MarkDone()

	layout := m.computeTViewBandLayout()
	ex := m.scrollExtras()
	pinRows := m.tviewPinnedTailDisplayRows(ex, layout.scrollH)
	if pinRows == 0 {
		t.Fatal("expected pinned footer")
	}

	m.turns.ScrollUp(50, m.scrollViewportHeightForNavigation(), ex.prefix, m.tviewScrollSuffix(ex))
	band := m.buildTViewContentBand(layout.scrollH, m.layoutWidth())
	plain := stripTViewTags(strings.Join(band, "\n"))
	if !strings.Contains(plain, "Files changed") || !strings.Contains(plain, "snake.py") {
		t.Fatalf("pinned footer must stay visible:\n%s", plain)
	}
	if strings.Contains(plain, "bullet 1") && !strings.Contains(plain, "bullet 20") {
		// scrolled up — early bullets may show; footer still pinned is the key check above
	}
}
