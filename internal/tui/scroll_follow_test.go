package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestShouldAutoFollowTranscript_WhileWorking(t *testing.T) {
	m := &model{
		width: 100, height: 30,
		turns:   components.NewTurnList(8),
		input:   components.NewInputLine(),
		agentCh: make(chan tea.Msg),
	}
	turn := m.turns.AddTurn(1, "run")
	turn.SetActive(true)
	for i := 0; i < 40; i++ {
		turn.AppendReply(strings.Repeat("log ", 15))
	}
	turn.FlushReply("")
	m.turns.ScrollUp(10, 10, nil, nil)
	if m.turns.AtBottom() {
		t.Fatal("setup: expected scrolled up")
	}
	if !m.shouldAutoFollowTranscript() {
		t.Fatal("must auto-follow transcript while agent is working")
	}
}

func TestShouldAutoFollowTranscript_IdleRespectsManualScroll(t *testing.T) {
	m := &model{
		width: 100, height: 30,
		turns: components.NewTurnList(8),
		input: components.NewInputLine(),
	}
	turn := m.turns.AddTurn(1, "done")
	turn.SetActive(false)
	turn.MarkDone()
	for i := 0; i < 40; i++ {
		turn.AppendReply(strings.Repeat("log ", 15))
	}
	turn.FlushReply("")
	m.turns.ScrollUp(5, 10, nil, nil)
	if m.turns.AtBottom() {
		t.Fatal("setup: expected scrolled up")
	}
	if m.shouldAutoFollowTranscript() {
		t.Fatal("idle manual scroll should not auto-follow")
	}
}

func TestBuildTViewContentBand_AutoFollowShowsLatestToolCall(t *testing.T) {
	setActiveBackend(BackendTView)
	m := &model{
		width:   100,
		height:  30,
		turns:   components.NewTurnList(8),
		input:   components.NewInputLine(),
		agentCh: make(chan tea.Msg),
	}
	turn := m.turns.AddTurn(1, "snake")
	turn.SetActive(true)
	turn.SetTasks([]*components.TaskEntry{
		{ID: "1", Description: "read snake.py", Status: components.StatusRunning},
	})
	for i := 0; i < 25; i++ {
		turn.AddToolCallSubtask("1", "read_file", "deliverables/snake-game/snake.py")
		turn.CompleteToolCall("", true, "read 10 lines (100 bytes)")
	}
	turn.AddToolCallSubtask("1", "read_file", "deliverables/snake-game/snake.py")
	turn.CompleteToolCall("", true, "read 99 lines (LATEST bytes)")

	layout := m.computeTViewBandLayout()
	ex := m.scrollExtras()
	m.turns.ScrollUp(50, m.scrollViewportHeightForNavigation(), ex.prefix, m.tviewScrollSuffix(ex))
	m.followTranscriptIfNeeded()

	band := m.buildTViewContentBand(layout.scrollH, m.layoutWidth())
	plain := stripTViewTags(strings.Join(band, "\n"))
	if !strings.Contains(plain, "LATEST bytes") {
		t.Fatalf("expected latest tool result visible after auto-follow:\n%s", plain)
	}
	if !strings.Contains(plain, "To-dos") {
		t.Fatalf("task panel should remain pinned:\n%s", plain)
	}
}
