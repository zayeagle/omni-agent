package tools

import "testing"

func TestSalvageWriteFileArgs_brokenJSON(t *testing.T) {
	raw := `{"path":"snake.py","content":"import os\nprint(1)"`
	args := SalvageWriteFileArgs(raw)
	if args["path"] != "snake.py" {
		t.Fatalf("path=%v", args["path"])
	}
	if args["content"] == "" {
		t.Fatal("expected salvaged content")
	}
}

func TestSalvageWriteFileArgs_validJSON(t *testing.T) {
	raw := `{"path":"a.go","content":"package main"}`
	args := SalvageWriteFileArgs(raw)
	if args["path"] != "a.go" || args["content"] != "package main" {
		t.Fatalf("args=%v", args)
	}
}
