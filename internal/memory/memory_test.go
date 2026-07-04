package memory

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEpisodicStoreAppendRecall(t *testing.T) {
	dir := t.TempDir()
	store, err := NewEpisodicStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Append(Episode{
		Type:    EpisodeFileChange,
		Summary: "Modified main.go via write_file",
		Tags:    []string{"main.go"},
		Project: dir,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := store.Recall("main.go write", dir, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 episode, got %d", len(got))
	}
}

func TestProjectIndexSearch(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "proj")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "calculator.go"), []byte("package main\nfunc Add(a,b int) int { return a+b }"), 0o644); err != nil {
		t.Fatal(err)
	}
	idx, err := NewProjectIndex(dir, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := idx.Rebuild(); err != nil {
		t.Fatal(err)
	}
	paths := idx.Search("calculator add function", 5)
	if len(paths) == 0 {
		t.Fatal("expected index hits")
	}
}

func TestManagerRecall(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "proj")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	m, err := NewManager(dir, root, true)
	if err != nil {
		t.Fatal(err)
	}
	_ = m.RecordEpisode(Episode{Type: EpisodeDecision, Summary: "Use minimal layout for snake game"})
	block := m.Recall("snake game layout")
	if block == "" {
		t.Fatal("expected recall block")
	}
}
