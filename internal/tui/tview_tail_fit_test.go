package tui

import (
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestCapTViewFlatTailPreserveSections_KeepsProjectAndFiles(t *testing.T) {
	var flat []string
	flat = append(flat, "header")
	for i := 0; i < 30; i++ {
		flat = append(flat, "summary line "+strings.Repeat("x", 20))
	}
	flat = append(flat, tviewMarkdownLabel+"Files changed"+tviewColorReset())
	flat = append(flat, "  deliverables/snake.py    +10  -2")
	flat = append(flat, tviewMarkdownLabel+components.CompletionProjectLocationLabel()+tviewColorReset())
	flat = append(flat, "  /tmp/snake-game")

	got := capTViewFlatTailPreserveSections(flat, 12)
	plain := stripTViewTags(strings.Join(got, "\n"))
	for _, want := range []string{"Files changed", "snake.py", "+10", "Project location", "/tmp/snake-game"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("missing %q in capped tail:\n%s", want, plain)
		}
	}
}

func TestBuildTViewContentBand_OversizedTailStillPins(t *testing.T) {
	setActiveBackend(BackendTView)
	m := &model{
		width: 100, height: 22,
		turns: components.NewTurnList(8),
		input: components.NewInputLine(),
	}
	turn := m.turns.AddTurn(1, "big report")
	var summary strings.Builder
	for i := 0; i < 60; i++ {
		summary.WriteString("- bullet ")
		summary.WriteString(strings.Repeat("z", 40))
		summary.WriteString("\n")
	}
	turn.RecordFileChange(components.FileChange{Path: "deliverables/snake-game/snake.py", Added: 50, Removed: 10})
	turn.SetCompletion(summary.String(), "/tmp/snake-game")
	turn.MarkDone()

	layout := m.computeTViewBandLayout()
	ex := m.scrollExtras()
	if !m.tviewPinsTail(ex, layout.scrollH) {
		t.Fatal("expected pin even when tail exceeds conv budget")
	}
	band := m.buildTViewContentBand(layout.scrollH, m.layoutWidth())
	if len(band) != layout.scrollH {
		t.Fatalf("band rows=%d want %d", len(band), layout.scrollH)
	}
	plain := stripTViewTags(strings.Join(band, "\n"))
	for _, want := range []string{"Files changed", "snake.py", "+50", "Project location", "/tmp/snake-game"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("missing %q in oversized tail frame:\n%s", want, plain)
		}
	}
}

func TestClipTViewDisplayLine_TailBiasKeepsPathSuffix(t *testing.T) {
	line := "  deliverables/very/long/path/to/snake-game/snake.py    +50  -10"
	got := clipTViewDisplayLine(line, 40)
	plain := strings.TrimSpace(stripTViewTags(got))
	if !strings.Contains(plain, "+50") || !strings.Contains(plain, "snake.py") {
		t.Fatalf("tail-biased clip should keep path suffix and stats: %q", plain)
	}
	if strings.HasPrefix(strings.TrimSpace(plain), "deliverables/very") {
		t.Fatalf("should not keep long path prefix at expense of suffix: %q", plain)
	}
}
