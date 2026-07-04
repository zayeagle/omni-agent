package memory

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// EpisodeType categorizes structured episodic memory records.
type EpisodeType string

const (
	EpisodeDecision   EpisodeType = "decision"
	EpisodeFileChange EpisodeType = "file_change"
	EpisodePreference EpisodeType = "preference"
	EpisodeError      EpisodeType = "error"
	EpisodeSummary    EpisodeType = "summary"
)

// Episode is a structured episodic memory entry persisted across sessions.
type Episode struct {
	ID        string      `json:"id"`
	Type      EpisodeType `json:"type"`
	Summary   string      `json:"summary"`
	Tags      []string    `json:"tags,omitempty"`
	SessionID string      `json:"session_id,omitempty"`
	Project   string      `json:"project,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// EpisodicStore appends and queries structured episodes (JSONL on disk).
type EpisodicStore struct {
	mu   sync.RWMutex
	path string
}

// NewEpisodicStore opens or creates episodes.jsonl under dir.
func NewEpisodicStore(dir string) (*EpisodicStore, error) {
	if dir == "" {
		dir = ".ai_history/memory"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "episodes.jsonl")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open episodic store: %w", err)
	}
	_ = f.Close()
	return &EpisodicStore{path: path}, nil
}

// Append writes one episode to the JSONL log.
func (s *EpisodicStore) Append(ep Episode) error {
	if s == nil {
		return nil
	}
	if ep.Timestamp.IsZero() {
		ep.Timestamp = time.Now()
	}
	if ep.ID == "" {
		ep.ID = fmt.Sprintf("ep-%d", ep.Timestamp.UnixNano())
	}
	data, err := json.Marshal(ep)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.OpenFile(s.path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(data, '\n'))
	return err
}

// Recall returns the most recent episodes matching query keywords (simple token overlap).
func (s *EpisodicStore) Recall(query string, project string, limit int) ([]Episode, error) {
	if s == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 8
	}
	eps, err := s.loadAll()
	if err != nil {
		return nil, err
	}
	qTokens := tokenize(query)
	if len(qTokens) == 0 {
		// No query: return recent project episodes
		return recentEpisodes(eps, project, limit), nil
	}
	type scored struct {
		ep    Episode
		score float64
	}
	var hits []scored
	for _, ep := range eps {
		if project != "" && ep.Project != "" && ep.Project != project {
			continue
		}
		sc := overlapScore(qTokens, tokenize(ep.Summary+" "+strings.Join(ep.Tags, " ")))
		if sc > 0 {
			hits = append(hits, scored{ep: ep, score: sc})
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		return hits[i].ep.Timestamp.After(hits[j].ep.Timestamp)
	})
	out := make([]Episode, 0, limit)
	for i := 0; i < len(hits) && len(out) < limit; i++ {
		out = append(out, hits[i].ep)
	}
	return out, nil
}

func (s *EpisodicStore) loadAll() ([]Episode, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f, err := os.Open(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	var eps []Episode
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var ep Episode
		if err := json.Unmarshal([]byte(line), &ep); err != nil {
			continue
		}
		eps = append(eps, ep)
	}
	return eps, sc.Err()
}

func recentEpisodes(eps []Episode, project string, limit int) []Episode {
	filtered := make([]Episode, 0, len(eps))
	for _, ep := range eps {
		if project != "" && ep.Project != "" && ep.Project != project {
			continue
		}
		filtered = append(filtered, ep)
	}
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Timestamp.After(filtered[j].Timestamp)
	})
	if len(filtered) > limit {
		filtered = filtered[:limit]
	}
	return filtered
}

// FormatRecallBlock renders episodes for injection into LLM context.
func FormatRecallBlock(eps []Episode) string {
	if len(eps) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("[PROJECT MEMORY — episodic recall]\n")
	for i, ep := range eps {
		b.WriteString(fmt.Sprintf("%d. [%s] %s", i+1, ep.Type, ep.Summary))
		if len(ep.Tags) > 0 {
			b.WriteString(" (")
			b.WriteString(strings.Join(ep.Tags, ", "))
			b.WriteString(")")
		}
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}
