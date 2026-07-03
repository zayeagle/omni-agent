package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/config"
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestTViewScrollHeight_AfterAgentChromeLock(t *testing.T) {
	m := &model{
		width:  108,
		height: 33,
		cfg:    &config.Config{Model: "test-model"},
		turns:  components.NewTurnList(20),
		input:  components.NewInputLine(),
	}
	m.turns.AddTurn(1, "build something")
	m.lockChromeBudget()

	// bubbletea layout chrome may inflate; tview scroll must stay usable.
	scrollH := tviewScrollHeight(33)
	if scrollH < tviewMinScroll {
		t.Fatalf("tview scroll collapsed after chrome lock: %d", scrollH)
	}
	if tviewHeaderRows+tviewInputRows+tviewFooterRows+scrollH > 33+2 {
		t.Fatalf("fixed panes + scroll exceed terminal")
	}
}

func TestComputeTViewPaneSizes_SmallTerminalStillScrolls(t *testing.T) {
	longFooter := strings.Repeat("log: /very/long/path/\n", 8)
	scrollH, inputH, footerH := computeTViewPaneSizes(24, 3, "→ placeholder\n\n", longFooter)
	if scrollH < 5 {
		t.Fatalf("small terminal lost scroll area: scroll=%d input=%d footer=%d", scrollH, inputH, footerH)
	}
	if 3+scrollH+inputH+footerH > 24 {
		t.Fatalf("overflow on 24 rows: %d", 3+scrollH+inputH+footerH)
	}
}

func TestComputeTViewPaneSizes_IdleLayout(t *testing.T) {
	input := "→ Type a message\n\n"
	footer := "model · 0%\nCtrl+C exit"
	scrollH, inputH, footerH := computeTViewPaneSizes(33, 3, input, footer)
	if scrollH < 10 {
		t.Fatalf("idle scroll too small: %d", scrollH)
	}
	_ = fmt.Sprintf("%d %d %d", inputH, footerH, scrollH)
}
