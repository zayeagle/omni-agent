package config

import (
	"os"
	"path/filepath"
	"testing"
)

// Minimal user config (API + provider only) must inherit tool/context defaults from Default().
func TestMergeFile_MinimalConfigUsesToolDefaults(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "minimal.json")
	minimal := `{
  "provider": "deepseek",
  "api_key": "sk-test",
  "model": "deepseek-chat",
  "timeout": 0,
  "max_turns": 0
}`
	if err := os.WriteFile(path, []byte(minimal), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadWithLayers(LoadOptions{GlobalConfigPath: path})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ToolResultMaxChars != 65536 {
		t.Fatalf("tool_result_max_chars = %d, want 65536 (code default)", cfg.ToolResultMaxChars)
	}
	if cfg.ReadFileDefaultLimit != 0 {
		t.Fatalf("read_file_default_limit = %d, want 0 (full file)", cfg.ReadFileDefaultLimit)
	}
	if cfg.ContextToolResultsKeepFull != 16 {
		t.Fatalf("context_tool_results_keep_full = %d, want 16", cfg.ContextToolResultsKeepFull)
	}
}
