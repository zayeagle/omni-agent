package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/llm"
)

func TestRepairToolCalls_writeFileFromFence(t *testing.T) {
	dir := t.TempDir()
	a := &Agent{outputDir: dir}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html></html>"), 0644); err != nil {
		t.Fatal(err)
	}
	calls := []llm.ToolCall{{
		Name:      "write_file",
		Arguments: map[string]interface{}{},
	}}
	content := "Assistant will write:\n```python\nprint('hi')\n```"
	a.repairToolCalls(calls, content)
	if calls[0].Arguments["path"] != "index.html" {
		t.Fatalf("path=%v", calls[0].Arguments["path"])
	}
	if calls[0].Arguments["content"] != "print('hi')" {
		t.Fatalf("content=%v", calls[0].Arguments["content"])
	}
}

func TestGuardWriteFile_blocksEmptyArgs(t *testing.T) {
	a := &Agent{}
	msg := a.guardWriteFile(map[string]interface{}{})
	if msg == "" || !strings.Contains(msg, "BLOCKED") {
		t.Fatalf("expected block, got %q", msg)
	}
}
