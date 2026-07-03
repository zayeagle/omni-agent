package agent

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/session"
)

// resolveVerifyProfile picks checks from session activity, user intent, and workspace manifests.
func resolveVerifyProfile(instruction, dir string, sess *session.Session) projectKind {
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
	if isDeliverablesWebWorkspace(dir) && !explicitGoIntent(strings.ToLower(instruction)) {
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

func inferVerifyProfileFromSession(sess *session.Session, dir string) projectKind {
	if sess == nil {
		return projectUnknown
	}
	htmlOps, goOps := 0, 0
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
				}
			}
		}
	}
	if htmlOps > 0 && htmlOps >= goOps {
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
		strings.Contains(lower, "index.html") ||
		(strings.Contains(lower, "snake") && (strings.Contains(lower, "game") || strings.Contains(lower, "游戏")))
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
	switch resolveVerifyProfile(instruction, verifyDir, sess) {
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
