package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Manager combines episodic store and project keyword index.
type Manager struct {
	mu       sync.Mutex
	dir      string
	project  string
	episodes *EpisodicStore
	index    *ProjectIndex
	enabled  bool
}

// NewManager creates a memory manager for project root (cwd or output dir).
func NewManager(dir, projectRoot string, enabled bool) (*Manager, error) {
	if !enabled {
		return &Manager{enabled: false}, nil
	}
	if dir == "" {
		dir = ".ai_history/memory"
	}
	ep, err := NewEpisodicStore(dir)
	if err != nil {
		return nil, err
	}
	idx, err := NewProjectIndex(dir, projectRoot)
	if err != nil {
		return nil, err
	}
	return &Manager{
		dir:      dir,
		project:  projectRoot,
		episodes: ep,
		index:    idx,
		enabled:  true,
	}, nil
}

func (m *Manager) Enabled() bool { return m != nil && m.enabled }

// SetProjectRoot updates the project path used for recall scoping and re-indexing.
func (m *Manager) SetProjectRoot(root string) {
	if !m.Enabled() || root == "" {
		return
	}
	m.mu.Lock()
	m.project = root
	if m.index != nil {
		m.index.root = root
	}
	m.mu.Unlock()
}

// RefreshIndex rebuilds the keyword index (async-safe via mutex).
func (m *Manager) RefreshIndex() error {
	if !m.Enabled() {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.index.Rebuild()
}

// RecordEpisode appends a structured memory entry.
func (m *Manager) RecordEpisode(ep Episode) error {
	if !m.Enabled() {
		return nil
	}
	if ep.Project == "" {
		ep.Project = m.project
	}
	return m.episodes.Append(ep)
}

// Recall builds a context block from episodic + index recall for query.
func (m *Manager) Recall(query string) string {
	if !m.Enabled() {
		return ""
	}
	var parts []string
	if eps, err := m.episodes.Recall(query, m.project, 6); err == nil {
		if block := FormatRecallBlock(eps); block != "" {
			parts = append(parts, block)
		}
	}
	if paths := m.index.Search(query, 8); len(paths) > 0 {
		if block := FormatSearchBlock(paths); block != "" {
			parts = append(parts, block)
		}
	}
	return strings.Join(parts, "\n\n")
}

// RecordFileChange records a file mutation episode.
func (m *Manager) RecordFileChange(sessionID, path, via string) {
	if !m.Enabled() || path == "" {
		return
	}
	_ = m.RecordEpisode(Episode{
		Type:      EpisodeFileChange,
		Summary:   fmt.Sprintf("Modified %s via %s", path, via),
		Tags:      []string{filepath.Base(path)},
		SessionID: sessionID,
	})
}

// RecordPreCompaction saves episodic summary before context compaction.
func (m *Manager) RecordPreCompaction(sessionID, digest string) {
	if !m.Enabled() || strings.TrimSpace(digest) == "" {
		return
	}
	if len(digest) > 500 {
		digest = digest[:500] + "…"
	}
	_ = m.RecordEpisode(Episode{
		Type:      EpisodeSummary,
		Summary:   digest,
		SessionID: sessionID,
	})
}

// DefaultProjectRoot picks cwd when projectRoot is empty.
func DefaultProjectRoot(projectRoot string) string {
	if projectRoot != "" {
		return projectRoot
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return cwd
}
