package tools

import "testing"

func TestNormalizeToolArgs_writeFileAliases(t *testing.T) {
	args := NormalizeToolArgs("write_file", map[string]interface{}{
		"file_path": "index.html",
		"body":      "<html></html>",
	})
	if stringArg(args, "path") != "index.html" {
		t.Fatalf("path=%q", args["path"])
	}
	if stringArg(args, "content") != "<html></html>" {
		t.Fatalf("content=%q", args["content"])
	}
}

func TestNormalizeToolArgs_nestedArguments(t *testing.T) {
	args := NormalizeToolArgs("write_file", map[string]interface{}{
		"arguments": map[string]interface{}{
			"path":    "main.go",
			"content": "package main",
		},
	})
	if stringArg(args, "path") != "main.go" {
		t.Fatalf("path=%q", args["path"])
	}
}

func TestNormalizeToolArgs_structuredPlanEmpty(t *testing.T) {
	args := NormalizeToolArgs("write_file", map[string]interface{}{})
	if MissingArgsError("write_file", args, "path", "content") == "" {
		t.Fatal("expected missing args error")
	}
}
