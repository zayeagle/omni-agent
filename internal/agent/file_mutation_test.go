package agent

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zayeagle/omnidev-agent/internal/llm"
)

func TestExecuteMemoryFirstMutation_singleAgentAsyncPersist(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.go")
	a := &Agent{readCache: newSessionReadCache()}
	res := a.executeMemoryFirstMutation(llm.ToolCall{
		Name: "write_file",
		Arguments: map[string]interface{}{
			"path":    path,
			"content": "package main",
		},
	})
	if res == nil || !res.Success {
		t.Fatalf("write: %+v", res)
	}
	got, ok := a.effectiveReadCache().contentForPath(path)
	if !ok || got != "package main" {
		t.Fatalf("memory: ok=%v got=%q", ok, got)
	}
	a.waitPendingPersists()
	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(onDisk) != "package main" {
		t.Fatalf("disk: %q", onDisk)
	}
}

func TestExecuteMemoryFirstMutation_editThenReadFromSibling(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "game.html")
	if err := os.WriteFile(path, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}

	shared := newSharedTaskContext()
	shared.ReadCache().Put(map[string]interface{}{"path": path}, "old")

	editor := &Agent{sharedCtx: shared}
	res := editor.executeMemoryFirstMutation(llm.ToolCall{
		Name: "edit_file",
		Arguments: map[string]interface{}{
			"path":        path,
			"old_snippet": "old",
			"new_snippet": "new",
		},
	})
	if res == nil || !res.Success {
		t.Fatalf("edit: %+v", res)
	}

	reader := &Agent{sharedCtx: shared}
	got, ok, _ := reader.effectiveReadCache().Get(map[string]interface{}{"path": path})
	if !ok || got != "new" {
		t.Fatalf("sibling should see memory update immediately: ok=%v got=%q", ok, got)
	}

	shared.WaitPersist()
	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(onDisk) != "new" {
		t.Fatalf("disk after async persist: %q", onDisk)
	}
}

func TestSharedTaskContext_WaitPersist_drainsQueue(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	shared := newSharedTaskContext()
	shared.PersistFileAsync(path, []byte("x"), nil)
	done := make(chan struct{})
	go func() {
		shared.WaitPersist()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("WaitPersist blocked too long")
	}
}
