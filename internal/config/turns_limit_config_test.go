package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMergeFile_ExplicitZeroMaxTurns(t *testing.T) {
	tmp := t.TempDir()
	global := filepath.Join(tmp, "global.json")
	if err := os.WriteFile(global, []byte(`{"max_turns": 20, "sub_agent_max_turns": 50}`), 0o644); err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(tmp, "project.json")
	if err := os.WriteFile(project, []byte(`{"max_turns": 0, "sub_agent_max_turns": 0, "read_file_default_limit": 0}`), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadWithLayers(LoadOptions{
		GlobalConfigPath:  global,
		ProjectConfigPath: project,
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MaxTurns != 0 {
		t.Fatalf("max_turns = %d, want 0", cfg.MaxTurns)
	}
	if cfg.SubAgentMaxTurns != 0 {
		t.Fatalf("sub_agent_max_turns = %d, want 0", cfg.SubAgentMaxTurns)
	}
	if cfg.ReadFileDefaultLimit != 0 {
		t.Fatalf("read_file_default_limit = %d, want 0", cfg.ReadFileDefaultLimit)
	}
}
