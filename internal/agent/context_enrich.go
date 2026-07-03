package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/session"
)

// ContextEnricher gathers relevant project knowledge to inject into LLM context,
// reducing back-and-forth LLM calls by providing comprehensive information upfront.
// This is Layer 2 of the token optimization funnel.
type ContextEnricher struct {
	workDir    string
	outputDir  string
	session    *session.Session
	maxLines   int
	guardInfo  string // cached project analysis from guard scan
}

// NewContextEnricher creates an enricher with the agent's current state.
func NewContextEnricher(workDir, outputDir string, sess *session.Session) *ContextEnricher {
	return &ContextEnricher{
		workDir:   workDir,
		outputDir: outputDir,
		session:   sess,
		maxLines:  50,
	}
}

// SetGuardInfo sets the cached project analysis.
func (ce *ContextEnricher) SetGuardInfo(info string) {
	ce.guardInfo = info
}

// EnrichForPlanning returns context relevant to task planning.
// This reduces the need for the LLM to ask exploratory questions.
func (ce *ContextEnricher) EnrichForPlanning(instruction string) string {
	var parts []string

	// 1. Project structure summary (if available from prior scan or file tree)
	if tree := ce.projectTreeSummary(); tree != "" {
		parts = append(parts, tree)
	}

	// 2. Relevant files from session history (already explored)
	if explored := ce.relevantExploredFiles(instruction); explored != "" {
		parts = append(parts, explored)
	}

	// 3. Known patterns/conventions from guard analysis
	if ce.guardInfo != "" {
		parts = append(parts, "[PROJECT CONVENTIONS]\n"+truncateLines(ce.guardInfo, 20))
	}

	// 4. Recently modified files (indicates active work area)
	if recent := ce.recentlyModifiedFiles(); recent != "" {
		parts = append(parts, recent)
	}

	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, "\n\n")
}

// EnrichForSubAgent returns focused context for a sub-agent working on a specific task.
func (ce *ContextEnricher) EnrichForSubAgent(taskDesc string) string {
	var parts []string

	// Relevant files that were already read in the parent session
	if explored := ce.relevantExploredFiles(taskDesc); explored != "" {
		parts = append(parts, explored)
	}

	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, "\n\n")
}

// projectTreeSummary returns a compact directory tree of the project.
func (ce *ContextEnricher) projectTreeSummary() string {
	dir := ce.outputDir
	if dir == "" {
		dir = ce.workDir
	}
	if dir == "" {
		return ""
	}

	var entries []string
	maxDepth := 3
	maxEntries := 30

	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if len(entries) >= maxEntries {
			return filepath.SkipAll
		}

		rel, _ := filepath.Rel(dir, path)
		if rel == "." {
			return nil
		}

		depth := strings.Count(rel, string(filepath.Separator))
		if depth > maxDepth {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Skip common noise directories
		name := info.Name()
		if info.IsDir() {
			skip := []string{".git", "node_modules", "vendor", ".cache", "__pycache__", ".ai_history"}
			for _, s := range skip {
				if name == s {
					return filepath.SkipDir
				}
			}
			entries = append(entries, rel+"/")
		} else {
			entries = append(entries, rel)
		}
		return nil
	})

	if len(entries) == 0 {
		return ""
	}

	sort.Strings(entries)
	return "[PROJECT STRUCTURE]\n" + strings.Join(entries, "\n")
}

// relevantExploredFiles finds files from session history that are relevant to the instruction.
func (ce *ContextEnricher) relevantExploredFiles(instruction string) string {
	if ce.session == nil {
		return ""
	}

	lower := strings.ToLower(instruction)
	readFiles := map[string]string{} // path -> last content snippet

	for _, e := range ce.session.EntriesCopy() {
		for _, tc := range e.AssistantToolCalls {
			if tc.Name != "read_file" {
				continue
			}
			p := strings.TrimSpace(fmt.Sprint(tc.Arguments["path"]))
			if p == "" {
				continue
			}
			readFiles[filepath.Clean(p)] = ""
		}
	}

	if len(readFiles) == 0 {
		return ""
	}

	// Score relevance: file name contains instruction keywords
	keywords := extractKeywords(lower)
	type scored struct {
		path  string
		score int
	}
	var relevant []scored

	for p := range readFiles {
		base := strings.ToLower(filepath.Base(p))
		dir := strings.ToLower(filepath.Dir(p))
		score := 0
		for _, kw := range keywords {
			if strings.Contains(base, kw) {
				score += 3
			} else if strings.Contains(dir, kw) {
				score += 1
			}
		}
		if score > 0 {
			relevant = append(relevant, scored{p, score})
		}
	}

	if len(relevant) == 0 {
		// Include all explored files as a fallback hint
		paths := make([]string, 0, len(readFiles))
		for p := range readFiles {
			paths = append(paths, p)
		}
		if len(paths) > 10 {
			paths = paths[:10]
		}
		sort.Strings(paths)
		return "[EXPLORED FILES]\n" + strings.Join(paths, "\n")
	}

	sort.Slice(relevant, func(i, j int) bool {
		return relevant[i].score > relevant[j].score
	})
	if len(relevant) > 8 {
		relevant = relevant[:8]
	}
	paths := make([]string, len(relevant))
	for i, r := range relevant {
		paths[i] = r.path
	}
	return "[RELEVANT FILES]\n" + strings.Join(paths, "\n")
}

// recentlyModifiedFiles returns files modified by recent tool calls.
func (ce *ContextEnricher) recentlyModifiedFiles() string {
	if ce.session == nil {
		return ""
	}

	modified := map[string]bool{}
	entries := ce.session.EntriesCopy()
	// Only look at last 20 entries for recency
	start := len(entries) - 20
	if start < 0 {
		start = 0
	}

	for _, e := range entries[start:] {
		for _, tc := range e.AssistantToolCalls {
			if tc.Name == "write_file" || tc.Name == "edit_file" {
				p := strings.TrimSpace(fmt.Sprint(tc.Arguments["path"]))
				if p != "" {
					modified[filepath.Clean(p)] = true
				}
			}
		}
	}

	if len(modified) == 0 {
		return ""
	}

	paths := make([]string, 0, len(modified))
	for p := range modified {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	if len(paths) > 10 {
		paths = paths[:10]
	}
	return "[RECENTLY MODIFIED]\n" + strings.Join(paths, "\n")
}

// extractKeywords splits instruction into meaningful keywords for matching.
func extractKeywords(lower string) []string {
	// Remove common stop words and short words
	stop := map[string]bool{
		"the": true, "a": true, "an": true, "is": true, "are": true,
		"to": true, "in": true, "on": true, "for": true, "of": true,
		"and": true, "or": true, "not": true, "with": true, "from": true,
		"this": true, "that": true, "it": true, "be": true, "do": true,
		"at": true, "by": true, "as": true, "if": true, "but": true,
		"我": true, "的": true, "了": true, "是": true, "在": true,
		"把": true, "将": true, "要": true, "和": true, "或": true,
	}

	words := strings.Fields(lower)
	var keywords []string
	for _, w := range words {
		w = strings.Trim(w, ".,;:!?()[]{}\"'")
		if len(w) < 3 {
			continue
		}
		if stop[w] {
			continue
		}
		keywords = append(keywords, w)
	}
	return keywords
}

func truncateLines(s string, maxLines int) string {
	lines := strings.Split(s, "\n")
	if len(lines) <= maxLines {
		return s
	}
	return strings.Join(lines[:maxLines], "\n") + "\n..."
}
