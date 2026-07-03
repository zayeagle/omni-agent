package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/llm"
	"github.com/zayeagle/omnidev-agent/internal/permissions"
	"github.com/zayeagle/omnidev-agent/internal/session"
	"github.com/zayeagle/omnidev-agent/internal/tools"
)

func TestDetectSingleFileWorkspace(t *testing.T) {
	dir := t.TempDir()
	if _, ok := detectSingleFileWorkspace(dir); ok {
		t.Fatal("empty dir should not be single-file")
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	rel, ok := detectSingleFileWorkspace(dir)
	if !ok || rel != "index.html" {
		t.Fatalf("want index.html, got %q ok=%v", rel, ok)
	}
	if err := os.WriteFile(filepath.Join(dir, "extra.js"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := detectSingleFileWorkspace(dir); ok {
		t.Fatal("two source files should not be single-file")
	}
}

func TestExplorationGuidanceSingleFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	g := explorationGuidance(dir)
	if !strings.Contains(g, "Single-file edit") || !strings.Contains(g, "index.html") {
		t.Fatalf("expected single-file guidance: %q", g)
	}
	if strings.Contains(g, "search_code to locate") {
		t.Fatal("single-file guidance should not push search_code")
	}
}

func TestBuildMessagesIncludesCodeExplorationGuidance(t *testing.T) {
	toolbox := tools.NewRegistry()
	tools.RegisterAll(toolbox)
	a := New(llm.NewMockProvider([]*llm.Response{{Content: "ok"}}), permissions.NewChecker(false), toolbox, session.New())
	msgs := a.buildMessages()
	if len(msgs) == 0 || msgs[0].Role != "system" {
		t.Fatal("expected system message first")
	}
	if !strings.Contains(msgs[0].Content, "search_code") || !strings.Contains(msgs[0].Content, "offset") {
		t.Fatalf("system prompt missing multi-file exploration guidance: %q", msgs[0].Content)
	}
}

func TestBuildMessagesSingleFileWorkspaceGuidance(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	toolbox := tools.NewRegistry()
	tools.RegisterAll(toolbox)
	a := New(llm.NewMockProvider([]*llm.Response{{Content: "ok"}}), permissions.NewChecker(false), toolbox, session.New())
	a.SetOutputDir(dir)
	msgs := a.buildMessages()
	if !strings.Contains(msgs[0].Content, "Single-file edit") {
		t.Fatalf("expected single-file guidance: %q", msgs[0].Content)
	}
}

func TestBuildMessagesPinsLatestReadFilePerPath(t *testing.T) {
	a := New(nil, nil, nil, session.New())
	a.SetContextSlimOptions(ContextSlimOptions{ToolResultsKeepFull: 1, GuardAnalysisMax: 4000})

	a.session.Add(session.Entry{Role: "user", Content: "hi"})
	a.addAssistantWithToolCalls("", []llm.ToolCall{{ID: "c1", Name: "read_file", Arguments: map[string]interface{}{"path": "index.html"}}})
	a.session.Add(session.Entry{
		Role: "tool",
		ToolCalls: []session.ToolCallEntry{{
			ID: "c1", Name: "read_file", Result: strings.Repeat("full ", 3000), Allowed: true,
		}},
	})
	a.addAssistantWithToolCalls("", []llm.ToolCall{{ID: "c2", Name: "list_dir", Arguments: map[string]interface{}{"path": "."}}})
	a.session.Add(session.Entry{
		Role: "tool",
		ToolCalls: []session.ToolCallEntry{{
			ID: "c2", Name: "list_dir", Result: "fresh listing", Allowed: true,
		}},
	})

	msgs := a.buildMessages()
	var readBody string
	for _, m := range msgs {
		if m.Role == "tool" && m.ToolCallID == "c1" {
			readBody = m.Content
		}
	}
	if strings.Contains(readBody, "archived") {
		t.Fatalf("latest read_file per path should stay full, got %q", readBody[:min(80, len(readBody))])
	}
}
