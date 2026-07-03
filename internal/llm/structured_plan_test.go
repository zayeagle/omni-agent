package llm

import (
	"strings"
	"testing"
)


func TestExtractToolCallsFromPlan_mergesParameterAliases(t *testing.T) {
	plan := &StructuredPlan{
		Steps: []Step{{
			ID:     "1",
			Action: "tool_call",
			Tool:   "write_file",
			Parameters: map[string]any{
				"path":    "index.html",
				"content": "hello",
			},
		}},
	}
	calls := ExtractToolCallsFromPlan(plan)
	if len(calls) != 1 {
		t.Fatalf("calls=%d", len(calls))
	}
	if calls[0].Arguments["path"] != "index.html" {
		t.Fatalf("path=%v", calls[0].Arguments["path"])
	}
}

func TestParseToolCallArguments_doubleEncoded(t *testing.T) {
	args := parseToolCallArguments("write_file", `"{\"path\":\"a.go\",\"content\":\"x\"}"`)
	if args["path"] != "a.go" {
		t.Fatalf("path=%v", args["path"])
	}
}

func TestParseToolCallArguments_salvageBrokenWriteFile(t *testing.T) {
	raw := `{"path":"snake.py","content":"import curses\nprint('hi')"`
	args := parseToolCallArguments("write_file", raw)
	if args["path"] != "snake.py" {
		t.Fatalf("path=%v", args["path"])
	}
	if !strings.Contains(args["content"].(string), "curses") {
		t.Fatalf("content=%v", args["content"])
	}
}
