package agent

import (
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/session"
)

// refreshProjectMemory rebuilds keyword index when output dir changes.
func (a *Agent) refreshProjectMemory() {
	if a.memory == nil || !a.memory.Enabled() {
		return
	}
	go func() {
		if err := a.memory.RefreshIndex(); err != nil {
			a.logRun("memory", "index refresh failed: %v", err)
		}
	}()
}

// recallMemoryBlock returns project memory context for the current turn.
func (a *Agent) recallMemoryBlock(query string) string {
	if a.memory == nil || !a.memory.Enabled() {
		return ""
	}
	return a.memory.Recall(query)
}

// recordMemoryFileChange logs a file mutation episode.
func (a *Agent) recordMemoryFileChange(path, via string) {
	if a.memory == nil || !a.memory.Enabled() || a.session == nil {
		return
	}
	a.memory.RecordFileChange(a.session.ID, path, via)
}

// recordMemoryPreCompaction saves digest before context compaction.
func (a *Agent) recordMemoryPreCompaction(entries []session.Entry, keepLast int) {
	if a.memory == nil || !a.memory.Enabled() || len(entries) <= keepLast {
		return
	}
	var b strings.Builder
	for _, e := range entries[:len(entries)-keepLast] {
		line := strings.TrimSpace(e.Content)
		if line == "" {
			continue
		}
		if len(line) > 120 {
			line = line[:120] + "…"
		}
		b.WriteString("[")
		b.WriteString(e.Role)
		b.WriteString("] ")
		b.WriteString(line)
		b.WriteByte('\n')
	}
	if a.session != nil {
		a.memory.RecordPreCompaction(a.session.ID, b.String())
	}
}

// auditToolCall records tool execution to observability audit log.
func (a *Agent) auditToolCall(tool, status, detail string) {
	if a.observer == nil || !a.observer.Enabled() || a.observer.Audit == nil {
		return
	}
	a.observer.Audit.ToolCall(a.activeSubtaskID, tool, status, detail)
	a.observer.Inc("tool_" + status)
}

// logMetricsSummary writes metrics snapshot to run log at turn boundaries.
func (a *Agent) logMetricsSummary() {
	if a.observer == nil || a.observer.Metrics == nil {
		return
	}
	if summary := a.observer.Metrics.FormatSummary(); summary != "" {
		a.logRun("metrics", "%s", summary)
	}
}
