package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMergeFile_ExplicitZeroTimeout(t *testing.T) {
	tmp := t.TempDir()
	global := filepath.Join(tmp, "global.json")
	if err := os.WriteFile(global, []byte(`{"timeout": 120, "sub_agent_timeout": 120}`), 0o644); err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(tmp, "project.json")
	if err := os.WriteFile(project, []byte(`{"timeout": 0, "sub_agent_timeout": 0}`), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadWithLayers(LoadOptions{
		GlobalConfigPath:  global,
		ProjectConfigPath: project,
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Timeout != 0 {
		t.Fatalf("timeout = %d, want 0 from project override", cfg.Timeout)
	}
	if cfg.SubAgentTimeout != 0 {
		t.Fatalf("sub_agent_timeout = %d, want 0", cfg.SubAgentTimeout)
	}
}

func TestMergeEnv_ZeroTimeout(t *testing.T) {
	t.Setenv("OMNIDEV_TIMEOUT", "0")
	t.Setenv("OMNIDEV_SUB_AGENT_TIMEOUT", "0")

	cfg := Default()
	cfg.Timeout = 120
	cfg.SubAgentTimeout = 120
	mergeEnv(cfg)

	if cfg.Timeout != 0 {
		t.Fatalf("timeout = %d, want 0 from env", cfg.Timeout)
	}
	if cfg.SubAgentTimeout != 0 {
		t.Fatalf("sub_agent_timeout = %d, want 0 from env", cfg.SubAgentTimeout)
	}
}
