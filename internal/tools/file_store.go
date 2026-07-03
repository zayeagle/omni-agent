package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PersistFileBytes writes content to path, creating parent directories as needed.
func PersistFileBytes(path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0644)
}

// PrepareWrite validates write args and returns the body to store.
func PrepareWrite(path, content string) ([]byte, string, error) {
	if IsPlaceholderWriteContent(content) {
		return nil, "", fmt.Errorf(
			"content looks like an internal context placeholder — call read_file(%q) and write real file data",
			path,
		)
	}
	var oldContent string
	if data, err := os.ReadFile(path); err == nil {
		oldContent = string(data)
	}
	added, removed := FileLineChange(oldContent, content)
	verb := "wrote"
	if oldContent != "" {
		verb = "updated"
	}
	return []byte(content), FormatChange(verb, path, added, removed), nil
}

// ApplyEdit applies a single old→new replacement on current bytes.
func ApplyEdit(current []byte, oldSnippet, newSnippet string) ([]byte, error) {
	content := string(current)
	if !strings.Contains(content, oldSnippet) {
		return nil, fmt.Errorf("old_snippet not found in file")
	}
	return []byte(strings.Replace(content, oldSnippet, newSnippet, 1)), nil
}
