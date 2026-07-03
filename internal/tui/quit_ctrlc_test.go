package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gdamore/tcell/v2"

	"github.com/zayeagle/omnidev-agent/internal/agent"
	"github.com/zayeagle/omnidev-agent/internal/config"
	"github.com/zayeagle/omnidev-agent/internal/permissions"
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func testAgent() *agent.Agent {
	return agent.New(nil, permissions.NewChecker(true), nil, nil)
}

func TestHandleCtrlC_InterruptsAgent(t *testing.T) {
	m := &model{
		width:  80,
		height: 24,
		cfg:    &config.Config{},
		agent:  testAgent(),
		turns:  components.NewTurnList(20),
		input:  components.NewInputLine(),
	}
	ch := make(chan tea.Msg, 1)
	m.agentCh = ch
	turn := m.turns.AddTurn(1, "do work")
	turn.SetActive(true)

	cmd := m.handleCtrlC()
	if cmd != nil {
		t.Fatalf("interrupt should not return quit cmd, got %v", cmd)
	}
	if !m.interrupted {
		t.Fatal("expected interrupted flag")
	}
	if m.quitting {
		t.Fatal("interrupt must not quit TUI")
	}
	if m.agentCh != nil {
		t.Fatal("agentCh should be cleared after interrupt")
	}
}

func TestHandleCtrlC_QuitsWhenIdle(t *testing.T) {
	m := &model{
		width:  80,
		height: 24,
		cfg:    &config.Config{},
		agent:  testAgent(),
		turns:  components.NewTurnList(20),
		input:  components.NewInputLine(),
	}

	cmd := m.handleCtrlC()
	if cmd == nil {
		t.Fatal("idle Ctrl+C should return tea.Quit cmd")
	}
	if !m.quitting {
		t.Fatal("expected quitting after idle Ctrl+C")
	}
}

func TestTcellToTeaKey_CtrlCAsRune(t *testing.T) {
	km := tcellToTeaKey(tcell.NewEventKey(tcell.KeyRune, 3, tcell.ModNone))
	if km.Type != tea.KeyCtrlC {
		t.Fatalf("rune 3 should map to Ctrl+C, got %v", km.Type)
	}
}
