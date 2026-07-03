package agent

import (
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/llm"
	"github.com/zayeagle/omnidev-agent/internal/session"
)

func TestGuardWriteFile_blocksPlaceholder(t *testing.T) {
	a := New(nil, nil, nil, nil)
	msg := a.guardWriteFile(map[string]interface{}{
		"path":    "index.html",
		"content": "[omitted 48 chars, 1 lines — written via tool]",
	})
	if msg == "" || !strings.Contains(msg, "placeholder") {
		t.Fatalf("expected block, got %q", msg)
	}
}

func TestGuardWriteFile_blocksRepeatedTinyOverwrite(t *testing.T) {
	a := New(nil, nil, nil, nil)
	a.noteWriteFileResult("index.html", strings.Repeat("x", 500), true)
	for i := 0; i < 2; i++ {
		if msg := a.guardWriteFile(map[string]interface{}{"path": "index.html", "content": "tiny"}); msg != "" {
			t.Fatalf("turn %d should pass guard, got %q", i+1, msg)
		}
	}
	if msg := a.guardWriteFile(map[string]interface{}{"path": "index.html", "content": "tiny"}); msg == "" {
		t.Fatal("expected block on third tiny overwrite")
	}
}

func TestSessionStoresFullWriteArgs(t *testing.T) {
	a := New(nil, nil, nil, session.New())
	big := strings.Repeat("a", 3000)
	a.addAssistantWithToolCalls("", []llm.ToolCall{{
		ID: "c1", Name: "write_file",
		Arguments: map[string]interface{}{"path": "main.go", "content": big},
	}})
	entries := a.session.EntriesCopy()
	if len(entries) != 1 {
		t.Fatalf("entries=%d", len(entries))
	}
	c, ok := entries[0].AssistantToolCalls[0].Arguments["content"].(string)
	if !ok || len(c) != len(big) {
		t.Fatalf("expected full content in session, got len=%d", len(c))
	}
}
