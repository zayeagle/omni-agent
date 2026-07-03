package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/zayeagle/omnidev-agent/internal/config"
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestRenderTViewFrame_AfterAgentStart(t *testing.T) {
	m := &model{
		width:  108,
		height: 33,
		cfg:    &config.Config{Model: "test-model"},
		turns:  components.NewTurnList(20),
		input:  components.NewInputLine(),
	}
	turn := m.turns.AddTurn(1, "implement snake game")
	turn.SetActive(true)
	m.agentCh = make(chan tea.Msg, 1)
	m.lockChromeBudget()

	f := renderTViewFrame(m)
	if strings.TrimSpace(f.Header) == "" {
		t.Fatal("header empty")
	}
	if !strings.Contains(f.Transcript, "implement snake game") {
		t.Fatalf("transcript missing user turn:\n%s", f.Transcript)
	}
	if !strings.Contains(f.Input, "Agent working") {
		t.Fatalf("input should show working placeholder:\n%s", f.Input)
	}
	if strings.TrimSpace(f.Footer) == "" {
		t.Fatal("footer empty")
	}
}

func TestRenderTViewFrame_DialogShowsInTranscript(t *testing.T) {
	m := &model{
		width:  80,
		height: 24,
		cfg:    &config.Config{Model: "test"},
		turns:  components.NewTurnList(20),
		input:  components.NewInputLine(),
	}
	m.turns.AddTurn(1, "plan task")
	m.planConfirming = true

	f := stripTViewTags(assembleTViewFrame(m))
	if !strings.Contains(f, "(Y)") && !strings.Contains(f, "Enter:") {
		t.Fatalf("plan dialog should render shortcut hints:\n%s", f)
	}
}

func TestAssembleTViewFrame_HasRegionDividers(t *testing.T) {
	m := &model{
		width:  100,
		height: 30,
		cfg:    &config.Config{Model: "test-model"},
		turns:  components.NewTurnList(20),
		input:  components.NewInputLine(),
	}
	frame := stripTViewTags(assembleTViewFrame(m))
	for _, label := range []string{"HEADER", "CONVERSATION", "INPUT", "FOOTER"} {
		if !strings.Contains(frame, label) {
			t.Fatalf("missing region divider %q:\n%s", label, frame)
		}
	}
}

func TestAssembleTViewFrame_ExactHeight(t *testing.T) {
	m := &model{
		width:  108,
		height: 33,
		cfg:    &config.Config{Model: "test-model"},
		turns:  components.NewTurnList(20),
		input:  components.NewInputLine(),
	}
	frame := assembleTViewFrame(m)
	if strings.Count(frame, "\n")+1 != m.effectiveHeight() && frame != "" {
		t.Fatalf("frame lines=%d want height=%d", strings.Count(frame, "\n")+1, m.effectiveHeight())
	}
	if frame == "" {
		t.Fatal("empty frame")
	}
}

func TestAssembleTViewFrame_AgentRunShowsInputBand(t *testing.T) {
	m := &model{
		width:  108,
		height: 33,
		cfg:    &config.Config{Model: "test-model"},
		turns:  components.NewTurnList(20),
		input:  components.NewInputLine(),
	}
	turn := m.turns.AddTurn(1, "build snake")
	turn.SetActive(true)
	m.agentCh = make(chan tea.Msg, 1)
	m.lockChromeBudget()

	frame := stripTViewTags(assembleTViewFrame(m))
	if !strings.Contains(frame, "INPUT") {
		t.Fatalf("missing input band:\n%s", frame)
	}
	if !strings.Contains(frame, "Agent working") {
		t.Fatalf("input band should show working placeholder:\n%s", frame)
	}
}
