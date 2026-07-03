package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/zayeagle/omnidev-agent/internal/session"
	"github.com/zayeagle/omnidev-agent/internal/tools"
)

// SharedTaskContext is the in-process shared memory for a multi-sub-task dispatch.
// Sub-agents keep private sessions; expensive/factual state lives here and updates in real time.
type SharedTaskContext struct {
	mu sync.RWMutex

	readCache *sessionReadCache

	// toolResults keys: "tool|path|query" etc.
	toolResults map[string]string

	taskDone map[string]taskCompletion

	// taskRunning: sub-tasks currently executing (id → short description)
	taskRunning map[string]string

	// paths edited since dispatch began (normalized)
	editedPaths map[string]struct{}

	persistWG   sync.WaitGroup
	pathLocks   map[string]*sync.Mutex
	pathLocksMu sync.Mutex
}

type taskCompletion struct {
	Summary   string
	Finished  time.Time
	ReadPaths []string
}

func newSharedTaskContext() *SharedTaskContext {
	return &SharedTaskContext{
		readCache:   newSessionReadCache(),
		toolResults: make(map[string]string),
		taskDone:    make(map[string]taskCompletion),
		taskRunning: make(map[string]string),
		editedPaths: make(map[string]struct{}),
	}
}

func (s *SharedTaskContext) ReadCache() *sessionReadCache {
	if s == nil {
		return nil
	}
	return s.readCache
}

func (s *SharedTaskContext) adoptReadCache(existing *sessionReadCache) {
	if s == nil || existing == nil {
		return
	}
	s.readCache.mergeFrom(existing)
}

func toolResultCacheKey(name string, args map[string]interface{}) string {
	path := normalizeToolPath(fmt.Sprint(args["path"]))
	query := strings.TrimSpace(fmt.Sprint(args["query"]))
	pattern := strings.TrimSpace(fmt.Sprint(args["pattern"]))
	switch name {
	case "read_file":
		return "read_file|" + readFileCacheKey(args)
	case "search_code":
		return "search_code|" + path + "|" + query
	case "search_file":
		return "search_file|" + path + "|" + pattern
	case "list_dir":
		return "list_dir|" + path
	default:
		return ""
	}
}

// GetCachedToolResult reports a prior successful tool output from another sub-agent.
func (s *SharedTaskContext) GetCachedToolResult(name string, args map[string]interface{}) (string, bool) {
	if s == nil {
		return "", false
	}
	key := toolResultCacheKey(name, args)
	if key == "" {
		return "", false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.toolResults[key]
	return v, ok
}

func (s *SharedTaskContext) PutCachedToolResult(name string, args map[string]interface{}, result string) {
	if s == nil || result == "" {
		return
	}
	key := toolResultCacheKey(name, args)
	if key == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.toolResults[key] = result
}

func (s *SharedTaskContext) InvalidatePath(path string) {
	if s == nil {
		return
	}
	norm := normalizeToolPath(path)
	if norm == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.invalidatePathLocked(norm)
}

// SetFileContent updates shared memory immediately (before or without waiting for disk).
func (s *SharedTaskContext) SetFileContent(path string, content []byte) int {
	if s == nil {
		return 0
	}
	norm := normalizeToolPath(path)
	if norm == "" {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.invalidatePathLocked(norm)
	args := map[string]interface{}{"path": path}
	s.readCache.hits[readFileCacheKey(args)] = string(content)
	s.readCache.pathLatest[norm] = string(content)
	delete(s.editedPaths, norm)
	return len(content)
}

// RefreshFileAfterMutation sets shared memory from newContent or re-reads disk (sync path).
func (s *SharedTaskContext) RefreshFileAfterMutation(path string, newContent []byte) (int, error) {
	if s == nil {
		return 0, nil
	}
	if len(newContent) == 0 {
		data, err := os.ReadFile(path)
		if err != nil {
			return 0, err
		}
		newContent = data
	}
	return s.SetFileContent(path, newContent), nil
}

// PersistFileAsync writes bytes to disk in the background; serializes per path.
func (s *SharedTaskContext) PersistFileAsync(path string, content []byte, onFail func(error)) {
	if s == nil {
		return
	}
	s.persistWG.Add(1)
	go func() {
		defer s.persistWG.Done()
		lock := s.pathLock(path)
		lock.Lock()
		defer lock.Unlock()
		if err := tools.PersistFileBytes(path, content); err != nil && onFail != nil {
			onFail(err)
		}
	}()
}

// WaitPersist blocks until async disk writes for this dispatch complete.
func (s *SharedTaskContext) WaitPersist() {
	if s == nil {
		return
	}
	s.persistWG.Wait()
}

// PathLock returns the per-path mutex used to serialize memory updates and disk writes.
func (s *SharedTaskContext) PathLock(path string) *sync.Mutex {
	return s.pathLock(path)
}

func (s *SharedTaskContext) pathLock(path string) *sync.Mutex {
	norm := normalizeToolPath(path)
	s.pathLocksMu.Lock()
	defer s.pathLocksMu.Unlock()
	if s.pathLocks == nil {
		s.pathLocks = make(map[string]*sync.Mutex)
	}
	if m, ok := s.pathLocks[norm]; ok {
		return m
	}
	m := &sync.Mutex{}
	s.pathLocks[norm] = m
	return m
}

func (s *SharedTaskContext) invalidatePathLocked(norm string) {
	s.readCache.InvalidatePath(norm)
	s.editedPaths[norm] = struct{}{}
	for k := range s.toolResults {
		if strings.Contains(k, norm) {
			delete(s.toolResults, k)
		}
	}
}

func (s *SharedTaskContext) RecordTaskStart(taskID, description string) {
	if s == nil || taskID == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.taskRunning[taskID] = truncateForDigest(strings.TrimSpace(description), 120)
}

func (s *SharedTaskContext) RecordTaskEnd(taskID string) {
	if s == nil || taskID == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.taskRunning, taskID)
}

func (s *SharedTaskContext) isPathEdited(path string) bool {
	if s == nil {
		return false
	}
	norm := normalizeToolPath(path)
	if norm == "" {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.editedPaths[norm]
	return ok
}

// PrefetchWorkspace loads the primary single-file workspace into shared memory before parallel sub-agents start.
func (s *SharedTaskContext) PrefetchWorkspace(outputDir, verifyDir string) int {
	if s == nil {
		return 0
	}
	dir, rel, ok := singleFileWorkspaceDir(outputDir, verifyDir)
	if !ok {
		return 0
	}
	path := filepath.Join(dir, rel)
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	return s.SetFileContent(path, data)
}

// SubAgentTaskBrief is appended to a sub-task instruction at start (compact shared-memory snapshot).
func (s *SharedTaskContext) SubAgentTaskBrief(currentTaskID string) string {
	if s == nil {
		return ""
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var b strings.Builder
	b.WriteString("\n\n[Shared memory snapshot — avoid duplicating sibling work]\n")
	if len(s.taskRunning) > 0 {
		ids := make([]string, 0, len(s.taskRunning))
		for id := range s.taskRunning {
			if id != currentTaskID {
				ids = append(ids, id)
			}
		}
		sort.Strings(ids)
		if len(ids) > 0 {
			b.WriteString("Siblings running now:\n")
			for _, id := range ids {
				b.WriteString("- Task " + id + ": " + s.taskRunning[id] + "\n")
			}
		}
	}
	if paths := s.readCache.loadedPaths(); len(paths) > 0 {
		b.WriteString("Files in shared memory (read_file returns [CACHED]; use edit_file to change):\n")
		for _, p := range paths {
			b.WriteString("- " + p + "\n")
		}
	}
	if len(b.String()) <= len("\n\n[Shared memory snapshot — avoid duplicating sibling work]\n") {
		return ""
	}
	return b.String()
}

func (s *SharedTaskContext) RecordTaskComplete(taskID, summary string, sess *session.Session) {
	if s == nil || taskID == "" {
		return
	}
	var readPaths []string
	if sess != nil {
		seen := map[string]struct{}{}
		for _, e := range sess.EntriesCopy() {
			for _, tc := range e.AssistantToolCalls {
				if tc.Name != "read_file" {
					continue
				}
				p := filepath.Clean(strings.TrimSpace(fmt.Sprint(tc.Arguments["path"])))
				if p != "" {
					seen[p] = struct{}{}
				}
			}
		}
		for p := range seen {
			readPaths = append(readPaths, p)
		}
		sort.Strings(readPaths)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.taskRunning, taskID)
	s.taskDone[taskID] = taskCompletion{
		Summary:   truncateForDigest(strings.TrimSpace(summary), 400),
		Finished:  time.Now(),
		ReadPaths: readPaths,
	}
}

// SubAgentSystemAddendum is injected into sub-agent system prompts.
func (s *SharedTaskContext) SubAgentSystemAddendum(currentTaskID string) string {
	if s == nil {
		return ""
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	var b strings.Builder
	b.WriteString("\n\n[SHARED MEMORY — live across parallel sub-agents; do NOT repeat work already done by siblings]\n")

	if len(s.taskRunning) > 0 {
		ids := make([]string, 0, len(s.taskRunning))
		for id := range s.taskRunning {
			if id != currentTaskID {
				ids = append(ids, id)
			}
		}
		sort.Strings(ids)
		if len(ids) > 0 {
			b.WriteString("Sub-tasks running now (do not repeat their exploration):\n")
			for _, id := range ids {
				b.WriteString("- Task " + id + ": " + s.taskRunning[id] + "\n")
			}
		}
	}

	if len(s.taskDone) > 0 {
		ids := make([]string, 0, len(s.taskDone))
		for id := range s.taskDone {
			if id != currentTaskID {
				ids = append(ids, id)
			}
		}
		sort.Strings(ids)
		if len(ids) > 0 {
			b.WriteString("Completed sub-tasks:\n")
			for _, id := range ids {
				tc := s.taskDone[id]
				line := fmt.Sprintf("- Task %s", id)
				if tc.Summary != "" {
					line += ": " + tc.Summary
				}
				b.WriteString(line + "\n")
			}
		}
	}

	if paths := s.readCache.loadedPaths(); len(paths) > 0 {
		b.WriteString("Files already loaded (use cached content — do NOT re-read unless listed as edited):\n")
		for _, p := range paths {
			if _, edited := s.editedPaths[p]; edited {
				b.WriteString("- " + p + " (edited — re-read only if you need the new content)\n")
			} else {
				b.WriteString("- " + p + "\n")
			}
		}
	}

	if len(s.toolResults) > 0 {
		b.WriteString("Cached tool results (identical calls return [CACHED]):\n")
		var readN, searchN, listN int
		for k := range s.toolResults {
			switch {
			case strings.HasPrefix(k, "read_file|"):
				readN++
			case strings.HasPrefix(k, "search_code|"), strings.HasPrefix(k, "search_file|"):
				searchN++
			case strings.HasPrefix(k, "list_dir|"):
				listN++
			}
		}
		if readN > 0 {
			b.WriteString(fmt.Sprintf("- %d read_file result(s)\n", readN))
		}
		if searchN > 0 {
			b.WriteString(fmt.Sprintf("- %d search result(s)\n", searchN))
		}
		if listN > 0 {
			b.WriteString(fmt.Sprintf("- %d list_dir result(s)\n", listN))
		}
	}

	b.WriteString("Rule: never re-read or re-search what is listed above; use edit_file on shared content.\n")
	return b.String()
}
