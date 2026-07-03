package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var workspaceSourceExts = map[string]bool{
	".html": true, ".htm": true,
	".js": true, ".mjs": true, ".cjs": true,
	".css": true, ".scss": true,
	".ts": true, ".tsx": true, ".jsx": true,
	".go": true,
	".py": true, ".rs": true, ".java": true,
	".vue": true, ".svelte": true,
}

// detectSingleFileWorkspace returns the sole editable source file under dir (relative to dir).
func detectSingleFileWorkspace(dir string) (relPath string, ok bool) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return "", false
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return "", false
	}
	files, err := listWorkspaceSourceFiles(dir)
	if err != nil || len(files) != 1 {
		return "", false
	}
	rel, err := filepath.Rel(dir, files[0])
	if err != nil {
		return filepath.Base(files[0]), true
	}
	return filepath.ToSlash(rel), true
}

func listWorkspaceSourceFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "node_modules" || name == "vendor" || name == ".ai_history" {
				return filepath.SkipDir
			}
			if strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if !workspaceSourceExts[ext] {
			return nil
		}
		files = append(files, path)
		return nil
	})
	return files, err
}

const multiFileExplorationGuidance = `

Code exploration (multi-file repos): Use search_code to locate symbols (file:line: text), then read_file with offset and limit for a window (±50–100 lines). Do NOT paginate through the same file across many turns. Full read without offset/limit is OK for small files or README. Do NOT call read_file again on a path you already fully read unless the file changed.`

const singleFileEditGuidance = `

Single-file edit workflow: The workspace has one primary source file. Call read_file once with only {"path":"..."} — omit offset and limit to load the entire file. Then edit_file with an exact old_snippet. Do NOT use search_code or paginated read_file on this file. After edit_file, verify with a small read_file window (±20 lines) around the change only — do not re-read the whole file unless the edit failed.`

func explorationGuidance(outputDir string) string {
	if rel, ok := detectSingleFileWorkspace(outputDir); ok {
		return singleFileEditGuidance + fmt.Sprintf("\n\nPrimary file: %s — read it fully once (no offset/limit), then edit.", rel)
	}
	return multiFileExplorationGuidance
}

// singleFileWorkspaceDir finds a one-source-file workspace (outputDir, verify dir, or deliverables/*).
func singleFileWorkspaceDir(outputDir, verifyDir string) (dir, rel string, ok bool) {
	for _, candidate := range []string{outputDir, verifyDir} {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		if r, ok := detectSingleFileWorkspace(candidate); ok {
			return candidate, r, true
		}
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", "", false
	}
	deliverables := filepath.Join(cwd, "deliverables")
	entries, err := os.ReadDir(deliverables)
	if err != nil {
		return "", "", false
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		sub := filepath.Join(deliverables, e.Name())
		if r, ok := detectSingleFileWorkspace(sub); ok {
			return sub, r, true
		}
	}
	return "", "", false
}

// collapseSingleFilePlan merges multiple implementation tasks into one when they target
// the same single-file workspace — avoids serial sub-agents re-exploring index.html.
func collapseSingleFilePlan(tasks []Task, instruction string, outputDir, verifyDir string) []Task {
	_, rel, ok := singleFileWorkspaceDir(outputDir, verifyDir)
	if !ok {
		return tasks
	}
	impl := implementationTasks(tasks)
	if len(impl) <= 1 {
		return tasks
	}
	desc := strings.TrimSpace(instruction)
	if desc == "" {
		parts := make([]string, 0, len(impl))
		for _, t := range impl {
			if s := strings.TrimSpace(t.Description); s != "" {
				parts = append(parts, s)
			}
		}
		desc = strings.Join(parts, "; ")
	}
	merged := Task{ID: "1", Description: desc}
	out := []Task{merged}
	sessDir := verifyDir
	if sessDir == "" {
		sessDir = outputDir
	}
	if v := findVerificationTask(tasks); v != nil {
		vcopy := *v
		vcopy.DependsOn = []string{"1"}
		out = append(out, vcopy)
	} else {
		out = ensureVerificationTask(out, instruction, sessDir, nil)
	}
	out = reconcileVerificationTask(out, instruction, sessDir, nil)
	_ = rel // used in log at call site
	return out
}
