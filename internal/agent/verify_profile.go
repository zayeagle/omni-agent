package agent

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/session"
)

// resolveVerifyProfile picks checks from session activity, user intent, and workspace manifests.
func resolveVerifyProfile(instruction, dir string, sess *session.Session) projectKind {
	return resolveVerifyProfileForPlan(instruction, dir, sess, nil)
}

// resolveVerifyProfileForPlan prefers implementation-task focus over stale HTML heuristics.
func resolveVerifyProfileForPlan(instruction, dir string, sess *session.Session, tasks []Task) projectKind {
	if k := inferVerifyProfileFromTasks(tasks); k != projectUnknown {
		return k
	}
	if k := inferVerifyProfileFromSession(sess, dir); k != projectUnknown {
		return k
	}
	return inferVerifyProfile(instruction, dir)
}

func (a *Agent) verifyProfile(instruction string) projectKind {
	return resolveVerifyProfile(instruction, a.resolveVerifyDir(), a.session)
}

// inferVerifyProfile picks mechanical checks from workspace manifests and user intent.
func inferVerifyProfile(instruction, dir string) projectKind {
	dir = strings.TrimSpace(dir)
	lower := strings.ToLower(instruction)
	if dir != "" && mentionsPythonWork(lower) && hasPythonSources(dir) {
		return projectPython
	}
	if dir != "" {
		if k := detectProjectKind(dir); k == projectPython && isDeliverablesWebWorkspace(dir) && !mentionsWebWork(lower) {
			return projectPython
		}
	}
	if isDeliverablesWebWorkspace(dir) && !explicitGoIntent(lower) && !mentionsPythonWork(lower) {
		return projectStaticWeb
	}
	if htmlPrimaryDeliverable(instruction, dir) {
		return projectStaticWeb
	}
	if dir != "" {
		return detectProjectKind(dir)
	}
	return projectUnknown
}

func inferVerifyProfileFromTasks(tasks []Task) projectKind {
	py, web, goScore := 0, 0, 0
	for _, t := range implementationTasks(tasks) {
		d := strings.ToLower(strings.TrimSpace(t.Description))
		if d == "" {
			continue
		}
		if mentionsPythonWork(d) {
			py += 3
		}
		if mentionsWebWork(d) {
			web += 3
		}
		if mentionsGoWork(d) {
			goScore += 3
		}
	}
	if py > web && py >= goScore && py > 0 {
		return projectPython
	}
	if goScore > web && goScore > py && goScore > 0 {
		return projectGo
	}
	if web > py && web >= goScore && web > 0 {
		return projectStaticWeb
	}
	return projectUnknown
}

func mentionsPythonWork(s string) bool {
	s = strings.ToLower(s)
	return strings.Contains(s, ".py") ||
		strings.Contains(s, "python") ||
		strings.Contains(s, "compileall") ||
		strings.Contains(s, "pytest")
}

func mentionsWebWork(s string) bool {
	s = strings.ToLower(s)
	return strings.Contains(s, ".html") ||
		strings.Contains(s, ".css") ||
		strings.Contains(s, ".js") ||
		strings.Contains(s, "html/css") ||
		strings.Contains(s, "markup") ||
		strings.Contains(s, "index.html") ||
		strings.Contains(s, "deliverables exist")
}

func mentionsGoWork(s string) bool {
	s = strings.ToLower(s)
	return strings.Contains(s, ".go") ||
		strings.Contains(s, "go build") ||
		strings.Contains(s, "go test") ||
		strings.Contains(s, "golang")
}

func inferVerifyProfileFromSession(sess *session.Session, dir string) projectKind {
	if sess == nil {
		return projectUnknown
	}
	htmlOps, goOps, pyOps := 0, 0, 0
	for _, e := range sess.EntriesCopy() {
		if e.Role != "tool" {
			continue
		}
		for _, tc := range e.ToolCalls {
			if tc.Error != "" || strings.TrimSpace(tc.Result) == "" {
				continue
			}
			path := strings.ToLower(toolCallPath(tc))
			switch tc.Name {
			case "write_file", "edit_file":
				switch {
				case strings.HasSuffix(path, ".html"), strings.HasSuffix(path, ".htm"),
					strings.HasSuffix(path, ".css"), strings.HasSuffix(path, ".js"):
					htmlOps++
				case strings.HasSuffix(path, ".go"):
					goOps++
				case strings.HasSuffix(path, ".py"):
					pyOps++
				}
			}
		}
	}
	if pyOps > 0 && pyOps >= htmlOps && pyOps >= goOps {
		return projectPython
	}
	if goOps > 0 && goOps > htmlOps {
		return projectGo
	}
	if htmlOps > 0 && htmlOps >= goOps && htmlOps >= pyOps {
		return projectStaticWeb
	}
	if isDeliverablesWebWorkspace(dir) && hasHTMLFiles(dir) {
		return projectStaticWeb
	}
	return projectUnknown
}

func toolCallPath(tc session.ToolCallEntry) string {
	if tc.Arguments == nil {
		return ""
	}
	switch v := tc.Arguments.(type) {
	case string:
		return v
	case map[string]interface{}:
		if p, ok := v["path"].(string); ok {
			return p
		}
	}
	return ""
}

func explicitGoIntent(lower string) bool {
	return strings.Contains(lower, "golang") ||
		strings.Contains(lower, " go ") ||
		strings.Contains(lower, "go.mod") ||
		strings.Contains(lower, "go binary") ||
		strings.Contains(lower, "go build")
}

func isDeliverablesWebWorkspace(dir string) bool {
	if dir == "" || !hasHTMLFiles(dir) {
		return false
	}
	return strings.Contains(filepath.ToSlash(dir), "/deliverables/")
}

func htmlPrimaryDeliverable(instruction, dir string) bool {
	lower := strings.ToLower(strings.TrimSpace(instruction))
	htmlIntent := strings.Contains(lower, "html") ||
		strings.Contains(lower, "网页") ||
		strings.Contains(lower, "web page") ||
		strings.Contains(lower, "browser") ||
		strings.Contains(lower, "static page") ||
		strings.Contains(lower, "index.html")
	if !htmlIntent {
		return false
	}
	if dir == "" {
		return true
	}
	if !hasHTMLFiles(dir) {
		return false
	}
	// HTML deliverable with no Go sources, or user did not ask for Go.
	if !hasGoSourceFiles(dir) {
		return true
	}
	return !strings.Contains(lower, "go ") && !strings.Contains(lower, "golang") && !strings.Contains(lower, "go.mod")
}

func hasHTMLFiles(dir string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext == ".html" || ext == ".htm" {
			found = true
		}
		return nil
	})
	return found
}

func hasGoSourceFiles(dir string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), ".go") && !strings.HasSuffix(d.Name(), "_test.go") {
			found = true
		}
		return nil
	})
	return found
}

// verificationTaskDescription builds the auto-appended verify sub-task text for the workspace.
func verificationTaskDescription(verifyDir, instruction string, sess *session.Session) string {
	return verificationTaskDescriptionForPlan(verifyDir, instruction, sess, nil)
}

func verificationTaskDescriptionForPlan(verifyDir, instruction string, sess *session.Session, tasks []Task) string {
	kind := resolveVerifyProfileForPlan(instruction, verifyDir, sess, tasks)
	return verificationTaskDescriptionForKind(kind, instruction)
}

func verificationTaskDescriptionForKind(kind projectKind, instruction string) string {
	switch kind {
	case projectStaticWeb:
		return verificationTaskPrefix + " confirm HTML/CSS/JS deliverables exist and are valid; fix broken markup or missing assets (no compile step)"
	case projectNode:
		return verificationTaskPrefix + " run npm run build or npm test when defined in package.json; fix failures until pass"
	case projectPython:
		return verificationTaskPrefix + " run python -m compileall; fix syntax errors until pass"
	case projectGo:
		if userExplicitlyWantsTests(instruction) {
			return verificationTaskPrefix + " run go build ./... and go test ./...; fix compile, test, and dependency issues until all pass"
		}
		return verificationTaskPrefix + " run go build ./...; fix compile and dependency issues until build passes"
	default:
		return verificationTaskPrefix + " confirm deliverables match the request; run project-appropriate checks only (no assumed go build)"
	}
}

// verifyLabelForProfile returns a short label for acceptance / progress messages.
func verifyLabelForProfile(instruction, dir string) string {
	switch resolveVerifyProfile(instruction, dir, nil) {
	case projectStaticWeb:
		return "deliverable check"
	case projectNode:
		return "npm check"
	case projectPython:
		return "python compileall"
	case projectGo:
		return "go build ./..."
	default:
		return "workspace check"
	}
}
