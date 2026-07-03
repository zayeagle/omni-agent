package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/zayeagle/omnidev-agent/internal/agent"
	"github.com/zayeagle/omnidev-agent/internal/config"
	"github.com/zayeagle/omnidev-agent/internal/permissions"
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestWindowSizeFilter_ClampOverreportedWidth(t *testing.T) {
	t.Setenv("COLUMNS", "80")
	t.Setenv("LINES", "27")

	filter := WindowSizeFilter()
	out := filter(nil, tea.WindowSizeMsg{Width: 200, Height: 30})
	msg, ok := out.(tea.WindowSizeMsg)
	if !ok {
		t.Fatalf("expected WindowSizeMsg, got %T", out)
	}
	if msg.Width > 80 {
		t.Fatalf("width=%d want <=80", msg.Width)
	}
	if msg.Height > 27 {
		t.Fatalf("height=%d want <=27", msg.Height)
	}
}

func TestWorkingAgent_OverreportedWidth_KeepsHeaderAndInput(t *testing.T) {
	t.Setenv("COLUMNS", "80")
	t.Setenv("LINES", "27")

	filter := WindowSizeFilter()
	out := filter(nil, tea.WindowSizeMsg{Width: 200, Height: 27})
	size := out.(tea.WindowSizeMsg)

	m := &model{
		width:  size.Width,
		height: size.Height,
		cfg:    &config.Config{Model: "deepseek/deepseek-v4-pro", Provider: "deepseek"},
		turns:  components.NewTurnList(20),
		input:  components.NewInputLine(),
		agent:  agent.New(nil, permissions.NewChecker(false), nil, nil),
	}
	m.agentCh = make(chan tea.Msg) // simulate agent loop running

	turn := m.turns.AddTurn(1, "继续完成未完成的代码修改")
	turn.Tasks = []*components.TaskEntry{
		{ID: "1", Description: "继续完成未完成的代码修改或功能开发，基于当前内存中的文件内容和上下文", Status: components.StatusRunning},
		{ID: "2", Description: "verify: confirm HTML/CSS/JS deliverables exist", Status: components.StatusPending},
	}
	turn.AddToolCall("read_file", "deliverables/snake-game/snake.py")
	turn.CompleteToolCall("read_file", true, "read 490 lines (17062 bytes)")

	frame := m.viewFrame()
	if m.viewLineCount() != m.effectiveHeight() {
		t.Fatalf("frame lines=%d want effectiveHeight=%d", m.viewLineCount(), m.effectiveHeight())
	}
	if w := maxLineDisplayWidth(frame); w > m.layoutWidth() {
		t.Fatalf("widest line=%d exceeds layout width=%d (would soft-wrap in terminal)", w, m.layoutWidth())
	}
	if !strings.Contains(frame, "omnidev-agent") {
		t.Fatal("header missing under over-reported width")
	}
	if !strings.Contains(frame, "→") {
		t.Fatal("input prompt missing under over-reported width")
	}
	if !strings.Contains(frame, "deepseek/deepseek-v4-pro") {
		t.Fatal("footer missing under over-reported width")
	}
}
