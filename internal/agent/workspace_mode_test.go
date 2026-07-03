package agent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCollapseSingleFilePlan(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	tasks := []Task{
		{ID: "1", Description: "fix buttons"},
		{ID: "2", Description: "fix game logic"},
		{ID: "3", Description: "verify: check", DependsOn: []string{"1", "2"}},
	}
	out := collapseSingleFilePlan(tasks, "fix snake game buttons and logic", dir, dir)
	if len(implementationTasks(out)) != 1 {
		t.Fatalf("want 1 impl task, got %d", len(implementationTasks(out)))
	}
	if implementationTasks(out)[0].Description != "fix snake game buttons and logic" {
		t.Fatalf("unexpected desc: %q", implementationTasks(out)[0].Description)
	}
}

func TestCollapseSingleFilePlan_skipsMultiFile(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "a.go"), []byte("package main"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "b.go"), []byte("package main"), 0o644)
	tasks := []Task{
		{ID: "1", Description: "task A"},
		{ID: "2", Description: "task B"},
	}
	out := collapseSingleFilePlan(tasks, "do work", dir, dir)
	if len(implementationTasks(out)) != 2 {
		t.Fatalf("multi-file should not collapse, got %d impl", len(implementationTasks(out)))
	}
}

func TestSessionReadCacheCloneAndMerge(t *testing.T) {
	parent := newSessionReadCache()
	args := map[string]interface{}{"path": "index.html"}
	parent.Put(args, "full file")
	child := parent.clone()
	child.Put(map[string]interface{}{"path": "index.html", "offset": float64(10)}, "chunk")
	parent.mergeFrom(child)
	got, ok, _ := parent.Get(map[string]interface{}{"path": "index.html", "offset": float64(10)})
	if !ok || got != "chunk" {
		t.Fatalf("mergeFrom failed: ok=%v got=%q", ok, got)
	}
}
