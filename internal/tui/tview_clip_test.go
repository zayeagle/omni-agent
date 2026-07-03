package tui

import (
	"strings"
	"testing"

	"github.com/mattn/go-runewidth"
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestClipTViewBoxPlain_PreservesTopRightCorner(t *testing.T) {
	plain := tviewPlainBoxTop(82)
	got, ok := clipTViewBoxPlain(plain, 80)
	if !ok {
		t.Fatal("expected box clip")
	}
	if !strings.HasSuffix(got, "╮") {
		t.Fatalf("top-right corner missing: %q", got)
	}
	if runewidth.StringWidth(got) != 80 {
		t.Fatalf("width=%d want 80", runewidth.StringWidth(got))
	}
}

func TestClipTViewDisplayLine_PreservesInputSideBorder(t *testing.T) {
	w := 80
	row := tviewStyleBoxSideRow(tviewPlainBoxSideRow("→ Agent working… (/yolo or Ctrl+Y to toggle mode)", w), true, false)
	clipped := clipTViewDisplayLine(row, w)
	plain := stripTViewTags(clipped)
	if !strings.HasSuffix(plain, "│") {
		t.Fatalf("right border missing after clip: %q", plain)
	}
}

func TestClipTViewDisplayLine_NoEllipsisOnTaggedDivider(t *testing.T) {
	w := 100
	div := tviewRegionDivider(w, "conversation")
	if strings.Contains(div, "…") || strings.Contains(div, "...") {
		t.Fatalf("divider must not contain ellipsis: %q", div)
	}
	clipped := clipTViewDisplayLine(div, w)
	if tviewDisplayWidth(clipped) != w {
		t.Fatalf("divider display width = %d want %d plain=%q", tviewDisplayWidth(clipped), w, stripTViewTags(clipped))
	}
}

func TestClipTViewLineWidths_DoesNotBreakInputBox(t *testing.T) {
	w := 80
	top := tviewBoxTop(w)
	row := tviewBoxRow(padPlainDisplayWidth("hello", w-4))
	bottom := tviewBoxBottom(w)
	lines := clipTViewLineWidths([]string{top, row, bottom}, w)
	for i, line := range lines {
		if strings.Contains(line, "…") || strings.Contains(line, "...") {
			t.Fatalf("line %d has ellipsis: %q", i, line)
		}
		if got := tviewDisplayWidth(line); got > w {
			t.Fatalf("line %d too wide: %d > %d", i, got, w)
		}
	}
}

func TestClipTViewDisplayLine_PadsToWidth(t *testing.T) {
	short := "[#34D399]hello[-:-]"
	got := clipTViewDisplayLine(short, 20)
	if tviewDisplayWidth(got) != 20 {
		t.Fatalf("display width = %d want 20: %q", tviewDisplayWidth(got), got)
	}
	if strings.TrimRight(stripTViewTags(got), " ") != "hello" {
		t.Fatalf("unexpected padded line: %q", got)
	}
}

func TestAssembleTViewFrame_PlanDialogLinesPadToWidth(t *testing.T) {
	m := &model{
		width: 100, height: 30,
		turns: components.NewTurnList(8),
		input: components.NewInputLine(),
	}
	m.turns.AddTurn(1, "plan")
	m.turns.LastTurn().SetTasks([]*components.TaskEntry{
		{ID: "1", Description: "implement", Status: components.StatusRunning},
	})
	m.planConfirming = true
	w := m.layoutWidth()
	for i, line := range strings.Split(assembleTViewFrame(m), "\n") {
		if got := tviewDisplayWidth(line); got != w {
			t.Fatalf("line %d width=%d want %d plain=%q", i, got, w, stripTViewTags(line))
		}
	}
}

func TestAssembleTViewFrame_NoStrayEllipsisOnDividers(t *testing.T) {
	m := &model{
		width: 120, height: 40,
		turns: components.NewTurnList(8),
		input: components.NewInputLine(),
	}
	m.turns.AddTurn(1, "hello")
	text := assembleTViewFrame(m)
	for _, line := range strings.Split(text, "\n") {
		plain := stripTViewTags(line)
		if strings.Contains(plain, "═══") && strings.Contains(line, "…") {
			t.Fatalf("divider line has unicode ellipsis: %q", plain)
		}
	}
}
