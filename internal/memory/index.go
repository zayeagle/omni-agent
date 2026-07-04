package memory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

var indexSkipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, ".ai_history": true,
}

var indexExtensions = map[string]bool{
	".go": true, ".md": true, ".json": true, ".html": true, ".js": true,
	".ts": true, ".tsx": true, ".css": true, ".yaml": true, ".yml": true,
	".toml": true, ".py": true, ".rs": true, ".java": true,
}

// ProjectIndex is a lightweight keyword inverted index for workspace recall.
type ProjectIndex struct {
	mu      sync.RWMutex
	root    string
	path    string
	entries map[string][]string // token -> relative paths
}

// NewProjectIndex loads or creates index.json under dir for root workspace.
func NewProjectIndex(dir, root string) (*ProjectIndex, error) {
	if dir == "" {
		dir = ".ai_history/memory"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	idx := &ProjectIndex{
		root:    root,
		path:    filepath.Join(dir, "index.json"),
		entries: make(map[string][]string),
	}
	if data, err := os.ReadFile(idx.path); err == nil {
		_ = json.Unmarshal(data, &idx.entries)
	}
	return idx, nil
}

// Rebuild walks root and rebuilds the keyword index (best-effort).
func (idx *ProjectIndex) Rebuild() error {
	if idx == nil || idx.root == "" {
		return nil
	}
	entries := make(map[string][]string)
	err := filepath.Walk(idx.root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			if info != nil && info.IsDir() && indexSkipDirs[info.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if !indexExtensions[ext] {
			return nil
		}
		if info.Size() > 256*1024 {
			return nil
		}
		rel, err := filepath.Rel(idx.root, path)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		for _, tok := range tokenize(string(data)) {
			if !containsPath(entries[tok], rel) {
				entries[tok] = append(entries[tok], rel)
			}
		}
		// Index path segments too
		for _, part := range strings.Split(rel, "/") {
			base := strings.TrimSuffix(part, ext)
			for _, tok := range tokenize(base) {
				if !containsPath(entries[tok], rel) {
					entries[tok] = append(entries[tok], rel)
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	idx.mu.Lock()
	idx.entries = entries
	idx.mu.Unlock()
	return idx.persist()
}

func containsPath(paths []string, p string) bool {
	for _, x := range paths {
		if x == p {
			return true
		}
	}
	return false
}

func (idx *ProjectIndex) persist() error {
	idx.mu.RLock()
	data, err := json.MarshalIndent(idx.entries, "", "  ")
	idx.mu.RUnlock()
	if err != nil {
		return err
	}
	tmp := idx.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, idx.path)
}

// Search returns ranked file paths for query tokens.
func (idx *ProjectIndex) Search(query string, limit int) []string {
	if idx == nil {
		return nil
	}
	if limit <= 0 {
		limit = 10
	}
	qTokens := tokenize(query)
	if len(qTokens) == 0 {
		return nil
	}
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	scores := make(map[string]int)
	for _, tok := range qTokens {
		for _, p := range idx.entries[tok] {
			scores[p]++
		}
	}
	type hit struct {
		path  string
		score int
	}
	var hits []hit
	for p, s := range scores {
		hits = append(hits, hit{path: p, score: s})
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		return hits[i].path < hits[j].path
	})
	out := make([]string, 0, limit)
	for i := 0; i < len(hits) && len(out) < limit; i++ {
		out = append(out, hits[i].path)
	}
	return out
}

// FormatSearchBlock renders index hits for LLM injection.
func FormatSearchBlock(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("[PROJECT MEMORY — indexed files]\n")
	for i, p := range paths {
		b.WriteString(fmt.Sprintf("%d. %s\n", i+1, p))
	}
	return strings.TrimRight(b.String(), "\n")
}
