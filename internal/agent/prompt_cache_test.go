package agent

import (
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/llm"
	"github.com/zayeagle/omnidev-agent/internal/permissions"
	"github.com/zayeagle/omnidev-agent/internal/session"
	"github.com/zayeagle/omnidev-agent/internal/tools"
)

func TestBuildMessagesStaticSystemStableAfterReads(t *testing.T) {
	toolbox := tools.NewRegistry()
	tools.RegisterAll(toolbox)
	a := New(llm.NewMockProvider(nil), permissions.NewChecker(false), toolbox, session.New())
	a.session.Add(session.Entry{Role: "user", Content: "build snake"})

	static1 := a.buildStaticSystem()
	msgs1 := a.buildMessages()

	a.addAssistantWithToolCalls("", []llm.ToolCall{{ID: "c1", Name: "read_file", Arguments: map[string]interface{}{"path": "main.go"}}})
	a.session.Add(session.Entry{
		Role: "tool",
		ToolCalls: []session.ToolCallEntry{{
			ID: "c1", Name: "read_file", Result: "package main", Allowed: true,
		}},
	})

	static2 := a.buildStaticSystem()
	msgs2 := a.buildMessages()

	if static1 != static2 {
		t.Fatalf("static system changed after read_file:\nbefore=%q\nafter=%q", static1[:min(80, len(static1))], static2[:min(80, len(static2))])
	}
	if strings.Contains(msgs1[0].Content, "Files already read") {
		t.Fatal("explored files should not be in static system")
	}
	if !strings.Contains(msgs2[len(msgs2)-1].Content, "Files already read") {
		t.Fatalf("explored files should be in session context tail, last=%q", msgs2[len(msgs2)-1].Content[:min(120, len(msgs2[len(msgs2)-1].Content))])
	}
}

func TestFrozenToolResultStableAcrossBuilds(t *testing.T) {
	a := New(nil, nil, nil, session.New())
	a.SetContextSlimOptions(ContextSlimOptions{ToolResultsKeepFull: 1})

	a.session.Add(session.Entry{Role: "user", Content: "hi"})
	a.addAssistantWithToolCalls("", []llm.ToolCall{{ID: "c1", Name: "list_dir", Arguments: map[string]interface{}{"path": "."}}})
	a.session.Add(session.Entry{
		Role: "tool",
		ToolCalls: []session.ToolCallEntry{{
			ID: "c1", Name: "list_dir", Result: strings.Repeat("old ", 500), Allowed: true,
		}},
	})
	a.addAssistantWithToolCalls("", []llm.ToolCall{{ID: "c2", Name: "read_file", Arguments: map[string]interface{}{"path": "b.go"}}})
	a.session.Add(session.Entry{
		Role: "tool",
		ToolCalls: []session.ToolCallEntry{{
			ID: "c2", Name: "read_file", Result: "fresh", Allowed: true,
		}},
	})

	_ = a.buildMessages()
	first := a.session.EntriesCopy()
	var frozen string
	for _, e := range first {
		for _, tc := range e.ToolCalls {
			if tc.ID == "c1" {
				frozen = tc.LLMResult
			}
		}
	}
	if frozen == "" || !strings.Contains(frozen, "archived") {
		t.Fatalf("c1 should be frozen archived, got %q", frozen)
	}

	a.session.Add(session.Entry{Role: "user", Content: "another"})
	_ = a.buildMessages()
	second := a.session.EntriesCopy()
	for _, e := range second {
		for _, tc := range e.ToolCalls {
			if tc.ID == "c1" && tc.LLMResult != frozen {
				t.Fatalf("frozen payload changed on rebuild: %q vs %q", frozen, tc.LLMResult)
			}
		}
	}
}

func TestAssistantToolCallsSlimmedInHistory(t *testing.T) {
	a := New(nil, nil, nil, session.New())
	a.session.Add(session.Entry{Role: "user", Content: "write"})
	a.addAssistantWithToolCalls("", []llm.ToolCall{{
		ID:   "w1",
		Name: "write_file",
		Arguments: map[string]interface{}{
			"path":    "main.go",
			"content": strings.Repeat("x", 4000),
		},
	}})

	msgs := a.buildMessages()
	var found bool
	for _, m := range msgs {
		if m.Role != "assistant" {
			continue
		}
		for _, tc := range m.ToolCalls {
			if tc.Name == "write_file" {
				found = true
				if _, ok := tc.Arguments["content"]; ok {
					t.Fatal("write_file content should be slimmed from LLM history")
				}
				if tc.Arguments["path"] != "main.go" {
					t.Fatal("path should remain")
				}
			}
		}
	}
	if !found {
		t.Fatal("missing assistant tool call")
	}
}

func TestFormatLLMUsage(t *testing.T) {
	got := formatLLMUsage(llm.Usage{PromptTokens: 1000, CachedPromptTokens: 800, CompletionTokens: 50})
	if !strings.Contains(got, "cached=800") || !strings.Contains(got, "80.0%") {
		t.Fatalf("unexpected: %q", got)
	}
}
