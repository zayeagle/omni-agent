package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/config"
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestChromeBudget_LockedAtAgentStart(t *testing.T) {
	t.Setenv("COLUMNS", "80")
	t.Setenv("LINES", "27")

	m := &model{
		width:  80,
		height: 27,
		cfg:    &config.Config{Model: "test-model"},
		turns:  components.NewTurnList(20),
		input:  components.NewInputLine(),
	}
	idleChrome := m.computeViewLayout().chromeH

	m.lockChromeBudget()
	lockedChrome := m.computeViewLayout().chromeH
	if lockedChrome < idleChrome {
		t.Fatalf("locked chrome=%d smaller than idle=%d", lockedChrome, idleChrome)
	}

	turn := m.turns.AddTurn(1, "build snake")
	for i := 0; i < 200; i++ {
		turn.AppendReply(fmt.Sprintf("tool output line %03d with padding to force scroll past viewport height", i))
	}
	turn.Tasks = []*components.TaskEntry{
		{ID: "1", Description: "long running task with a very long description that could wrap in the todo panel", Status: components.StatusRunning},
	}
	after := m.viewLineCount()
	if after > m.effectiveHeight() {
		t.Fatalf("frame overflow: lines=%d > height=%d (header would be clipped)", after, m.effectiveHeight())
	}
	if lockedChrome != m.computeViewLayout().chromeH {
		t.Fatalf("chrome budget changed mid-run: %d -> %d", lockedChrome, m.computeViewLayout().chromeH)
	}
	frame := m.viewFrame()
	if !strings.Contains(frame, "omnidev-agent") {
		t.Fatal("header missing after mid-run content growth")
	}
	if !strings.Contains(frame, "→") {
		t.Fatal("input missing after mid-run content growth")
	}
	if w := maxLineDisplayWidth(frame); w > m.layoutWidth() {
		t.Fatalf("widest line=%d exceeds layout width=%d", w, m.layoutWidth())
	}
}
