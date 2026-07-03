package tools

import (
	"context"
	"fmt"
	"os"

	"github.com/zayeagle/omnidev-agent/internal/permissions"
)

// ── write_file ──

type writeFileTool struct{}

func (t *writeFileTool) Name() string        { return "write_file" }
func (t *writeFileTool) Description() string {
	return "Create or overwrite a file. REQUIRED JSON args: {\"path\":\"relative/file\",\"content\":\"full body\"}. " +
		"Never call with empty {} — path and content MUST be inside the tool_call arguments, not in assistant text alone."
}
func (t *writeFileTool) Level() permissions.Level { return permissions.LevelDangerous }
func (t *writeFileTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"path": map[string]interface{}{
			"type":        "string",
			"description": "Path to the file to write.",
			"required":    true,
		},
		"content": map[string]interface{}{
			"type":        "string",
			"description": "Content to write to the file.",
			"required":    true,
		},
	}
}
func (t *writeFileTool) Execute(ctx context.Context, args map[string]interface{}) *Result {
	args = NormalizeToolArgs(t.Name(), args)
	if msg := MissingArgsError(t.Name(), args, "path", "content"); msg != "" {
		return ErrResult(msg)
	}
	path := stringArg(args, "path")
	content := stringArg(args, "content")
	if IsPlaceholderWriteContent(content) {
		return ErrResult(fmt.Sprintf(
			"content looks like an internal context placeholder — call read_file(%q) and write real file data",
			path,
		))
	}

	newBytes, msg, err := PrepareWrite(path, content)
	if err != nil {
		return ErrResult(err.Error())
	}
	if err := PersistFileBytes(path, newBytes); err != nil {
		return ErrResult(err.Error())
	}
	return OkResult(msg)
}

// ── edit_file ──

type editFileTool struct{}

func (t *editFileTool) Name() string        { return "edit_file" }
func (t *editFileTool) Description() string {
	return "Apply a targeted text replacement in a file. REQUIRED: path, old_snippet (exact match from read_file), new_snippet. " +
		"This is the primary way to fix HTML/JS/CSS — do not use shell sed/awk to edit."
}
func (t *editFileTool) Level() permissions.Level { return permissions.LevelDangerous }
func (t *editFileTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"path": map[string]interface{}{
			"type":        "string",
			"description": "Path to the file to edit.",
			"required":    true,
		},
		"old_snippet": map[string]interface{}{
			"type":        "string",
			"description": "The exact text to find and replace.",
			"required":    true,
		},
		"new_snippet": map[string]interface{}{
			"type":        "string",
			"description": "The replacement text.",
			"required":    true,
		},
	}
}
func (t *editFileTool) Execute(ctx context.Context, args map[string]interface{}) *Result {
	args = NormalizeToolArgs(t.Name(), args)
	if msg := MissingArgsError(t.Name(), args, "path", "old_snippet"); msg != "" {
		return ErrResult(msg)
	}
	path := stringArg(args, "path")
	oldSnippet := stringArg(args, "old_snippet")
	newSnippet := stringArg(args, "new_snippet")

	data, err := os.ReadFile(path)
	if err != nil {
		return ErrResult(err.Error())
	}
	newBytes, err := ApplyEdit(data, oldSnippet, newSnippet)
	if err != nil {
		return ErrResult(err.Error())
	}
	if err := PersistFileBytes(path, newBytes); err != nil {
		return ErrResult(err.Error())
	}
	added, removed := SnippetLineChange(oldSnippet, newSnippet)
	return OkResult(FormatChange("edited", path, added, removed))
}
