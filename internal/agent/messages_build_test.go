package agent

import (
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/llm"
	"github.com/zayeagle/omnidev-agent/internal/session"
)

func TestBuildMessages_RepairsInterruptedToolCalls(t *testing.T) {
	a := New(nil, nil, nil, session.New())
	a.session.Add(session.Entry{Role: "user", Content: "fix bug"})
	a.addAssistantWithToolCalls("", []llm.ToolCall{
		{ID: "c1", Name: "read_file", Arguments: map[string]interface{}{"path": "main.go"}},
		{ID: "c2", Name: "edit_file", Arguments: map[string]interface{}{"path": "main.go"}},
	})
	// Only first tool completed — simulates interrupt mid-turn.
	a.session.Add(session.Entry{
		Role: "tool",
		ToolCalls: []session.ToolCallEntry{{
			ID: "c1", Name: "read_file", Result: "package main", Allowed: true,
		}},
	})

	msgs := a.buildMessages()
	if err := validateToolCallChain(msgs); err != nil {
		t.Fatal(err)
	}

	var c2Found bool
	for _, m := range msgs {
		if m.Role == "tool" && m.ToolCallID == "c2" {
			c2Found = true
			if m.Content == "" {
				t.Fatal("expected synthetic tool result for c2")
			}
		}
	}
	if !c2Found {
		t.Fatal("expected repaired tool message for c2")
	}
}

func validateToolCallChain(msgs []llm.Message) error {
	var pending []string
	for _, m := range msgs {
		if m.Role == "assistant" && len(m.ToolCalls) > 0 {
			for _, tc := range m.ToolCalls {
				pending = append(pending, toolCallID(tc.ID, tc.Name))
			}
			continue
		}
		if m.Role == "tool" {
			if len(pending) == 0 {
				continue
			}
			id := m.ToolCallID
			matched := false
			for i, p := range pending {
				if p == id {
					pending = append(pending[:i], pending[i+1:]...)
					matched = true
					break
				}
			}
			if !matched && len(pending) > 0 {
				pending = pending[1:]
			}
		}
	}
	if len(pending) > 0 {
		return errIncompleteToolChain
	}
	return nil
}

var errIncompleteToolChain = &incompleteToolChainError{}

type incompleteToolChainError struct{}

func (e *incompleteToolChainError) Error() string {
	return "assistant tool_calls without matching tool responses"
}
