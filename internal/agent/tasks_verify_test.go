package agent

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureVerificationTask_BuildOnlyByDefault(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module x\n\ngo 1.24\n")
	writeFile(t, filepath.Join(dir, "main.go"), "package main\nfunc main() {}\n")
	tasks := []Task{{ID: "1", Description: "implement snake game"}}
	out := ensureVerificationTask(tasks, "implement snake game in Go", dir, nil)
	if len(out) != 2 {
		t.Fatalf("len=%d want 2", len(out))
	}
	desc := out[1].Description
	if !IsVerificationTask(out[1]) {
		t.Fatalf("task 2 should be verify: %+v", out[1])
	}
	if strings.Contains(desc, "go test") {
		t.Fatalf("default verify should not require go test: %q", desc)
	}
	if !strings.Contains(desc, "go build") {
		t.Fatalf("verify should require go build: %q", desc)
	}
}

func TestEnsureVerificationTask_IncludesTestsWhenRequested(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module x\n\ngo 1.24\n")
	tasks := []Task{{ID: "1", Description: "implement feature"}}
	out := ensureVerificationTask(tasks, "implement feature with unit tests", dir, nil)
	desc := out[1].Description
	if !strings.Contains(desc, "go test") {
		t.Fatalf("expected go test when user asked for tests: %q", desc)
	}
}

func TestEnsureVerificationTaskAppendsOnce(t *testing.T) {
	tasks := []Task{
		{ID: "1", Description: "implement feature"},
	}
	out := ensureVerificationTask(tasks, "implement feature", t.TempDir(), nil)
	if len(out) != 2 {
		t.Fatalf("len=%d want 2", len(out))
	}
	if !IsVerificationTask(out[1]) {
		t.Fatalf("task 2 should be verify: %+v", out[1])
	}
	if len(out[1].DependsOn) != 1 || out[1].DependsOn[0] != "1" {
		t.Fatalf("depends_on=%v", out[1].DependsOn)
	}
	out2 := ensureVerificationTask(out, "implement feature", t.TempDir(), nil)
	if len(out2) != 2 {
		t.Fatalf("should not duplicate verify task, len=%d", len(out2))
	}
}

func TestEnsureVerificationTask_StaticHTML(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.html"), "<!DOCTYPE html><html><body>game</body></html>\n")
	tasks := []Task{{ID: "1", Description: "snake game html"}}
	out := ensureVerificationTask(tasks, "implement snake game in HTML", dir, nil)
	desc := out[1].Description
	if strings.Contains(desc, "go build") {
		t.Fatalf("HTML task should not mention go build: %q", desc)
	}
	if !strings.Contains(desc, "HTML") {
		t.Fatalf("expected HTML deliverable verify: %q", desc)
	}
}

func TestLeafTaskIDs(t *testing.T) {
	tasks := []Task{
		{ID: "1", Description: "a"},
		{ID: "2", Description: "b", DependsOn: []string{"1"}},
	}
	leaves := leafTaskIDs(tasks)
	if len(leaves) != 1 || leaves[0] != "2" {
		t.Fatalf("leaves=%v", leaves)
	}
}
