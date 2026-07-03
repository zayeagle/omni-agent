package tui

import (
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/agent"
)

func TestAgentFollowUp_NoOp(t *testing.T) {
	m := &model{lastToolName: "shell_exec"}
	if c := m.agentFollowUpCmd(agent.ToolResultMsg{Success: true}); c != nil {
		t.Fatal("agentFollowUpCmd should be a no-op (no ClearScreen)")
	}
}

func TestReflowTerminalCmd_NoOp(t *testing.T) {
	m := &model{lastToolName: "shell_exec"}
	if c := m.reflowTerminalCmd(); c != nil {
		t.Fatal("reflowTerminalCmd should be a no-op (no ClearScreen)")
	}
}
