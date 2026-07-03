package tui

import (
	"testing"
	"time"

	"github.com/zayeagle/omnidev-agent/internal/agent"
)

func TestAgentFollowUp_OnlyShellResult(t *testing.T) {
	m := &model{lastToolName: "read_file"}
	if c := m.agentFollowUpCmd(agent.ToolResultMsg{Success: true}); c != nil {
		t.Fatal("read_file result should not reflow")
	}
	m.lastToolName = "shell_exec"
	if c := m.agentFollowUpCmd(agent.ToolResultMsg{Success: true}); c == nil {
		t.Fatal("shell_exec result should reflow")
	}
}

func TestReflowTerminalCmd_Debounced(t *testing.T) {
	m := &model{lastToolName: "shell_exec"}
	first := m.reflowTerminalCmd()
	if first == nil {
		t.Fatal("expected first reflow")
	}
	if c := m.reflowTerminalCmd(); c != nil {
		t.Fatal("expected debounced reflow")
	}
	m.lastReflow = time.Now().Add(-reflowDebounce)
	if c := m.reflowTerminalCmd(); c == nil {
		t.Fatal("expected reflow after debounce window")
	}
}
