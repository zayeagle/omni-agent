package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyProjectWorkspace_BuildOnly(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/test\n\ngo 1.24\n")
	writeFile(t, filepath.Join(dir, "main.go"), "package main\n\nfunc main() {}\n")

	summary, ok := VerifyProjectWorkspace(t.Context(), dir, "implement Go CLI", nil)
	if !ok {
		t.Fatalf("expected build ok, got %q", summary)
	}
	if summary == "" || !strings.Contains(summary, "Build check passed") {
		t.Fatalf("unexpected summary: %q", summary)
	}
}

func TestVerifyProjectWorkspace_StaticHTML(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.html"), "<!DOCTYPE html><html><body><h1>game</h1></body></html>\n")
	summary, ok := VerifyProjectWorkspace(t.Context(), dir, "implement snake game in HTML", nil)
	if !ok {
		t.Fatalf("expected deliverable ok, got %q", summary)
	}
	if strings.Contains(summary, "go build") {
		t.Fatalf("HTML verify should not run go build: %q", summary)
	}
	if !strings.Contains(summary, "Deliverable check passed") {
		t.Fatalf("unexpected summary: %q", summary)
	}
}

func TestVerifyProjectWorkspace_SkipsWithoutGoMod(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "main.py"), "print('hi')\n")
	summary, ok := VerifyProjectWorkspace(t.Context(), dir, "python script", nil)
	if !ok {
		t.Fatalf("expected python compile ok or skip, got %q", summary)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
