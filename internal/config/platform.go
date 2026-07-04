package config

import (
	"github.com/zayeagle/omnidev-agent/internal/memory"
	"github.com/zayeagle/omnidev-agent/internal/observability"
)

func boolDefault(v *bool, def bool) bool {
	if v == nil {
		return def
	}
	return *v
}

func (c *Config) MemoryEnabled() bool {
	return boolDefault(c.MemoryEnabledFlag, true)
}

func (c *Config) ObservabilityEnabled() bool {
	return boolDefault(c.ObservabilityEnabledFlag, true)
}

func (c *Config) TaskQueueEnabled() bool {
	return boolDefault(c.TaskQueueEnabledFlag, true)
}

func (c *Config) MemoryDirOrDefault() string {
	if c.MemoryDir != "" {
		return c.MemoryDir
	}
	return ".ai_history/memory"
}

func (c *Config) AuditDirOrDefault() string {
	if c.AuditDir != "" {
		return c.AuditDir
	}
	return ".ai_history/audit"
}

func (c *Config) CheckpointDirOrDefault() string {
	return ".ai_history/checkpoints"
}

// NewMemoryManager builds the project memory layer from config.
func (c *Config) NewMemoryManager(projectRoot string) (*memory.Manager, error) {
	return memory.NewManager(c.MemoryDirOrDefault(), projectRoot, c.MemoryEnabled())
}

// NewObserver builds audit/trace/metrics from config.
func (c *Config) NewObserver(sessionID string) (*observability.Observer, error) {
	return observability.NewObserver(c.AuditDirOrDefault(), sessionID, c.ObservabilityEnabled())
}
