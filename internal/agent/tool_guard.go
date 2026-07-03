package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const maxWholeTestFileWriteBytes = 4096

// validateTestFileWrite blocks large whole-file rewrites of existing *_test.go files.
func (a *Agent) validateTestFileWrite(toolName string, args map[string]interface{}) (string, bool) {
	if toolName != "write_file" {
		return "", true
	}
	path := strings.TrimSpace(fmt.Sprint(args["path"]))
	if path == "" || !strings.HasSuffix(strings.ToLower(path), "_test.go") {
		return "", true
	}
	content, _ := args["content"].(string)
	if len(content) <= maxWholeTestFileWriteBytes {
		return "", true
	}
	abs := path
	if a.outputDir != "" {
		if joined := filepath.Join(a.outputDir, path); !filepath.IsAbs(path) {
			abs = joined
		}
	}
	if _, err := os.Stat(abs); err != nil {
		if _, err2 := os.Stat(path); err2 != nil {
			return "", true // new test file
		}
		abs = path
	}
	return fmt.Sprintf(
		"BLOCKED: existing _test.go (%d bytes) — use edit_file for targeted changes instead of rewriting the whole file (reduces context bloat)",
		len(content),
	), false
}

func blockShellSourceRead(cmd string) string {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" {
		return ""
	}
	lower := strings.ToLower(cmd)
	if isAllowedShellCommand(lower) {
		return ""
	}
	readMarkers := []string{"sed ", "sed\t", "grep ", "egrep ", "fgrep ", "head ", "tail ", "cat ", "awk ", "wc ", "less ", "more ", "nl "}
	for _, m := range readMarkers {
		if strings.Contains(lower, m) {
			return "BLOCKED: use read_file to inspect source files, then edit_file to change them — shell_exec is for build/test/install commands only"
		}
	}
	return ""
}

func isAllowedShellCommand(lower string) bool {
	allowed := []string{
		"go build", "go test", "go mod", "go vet", "go fmt", "go install",
		"npm install", "npm test", "npm run", "npm ci",
		"make ", "cargo build", "cargo test",
		"python -m pytest", "pytest ",
	}
	for _, a := range allowed {
		if strings.Contains(lower, a) {
			return true
		}
	}
	return false
}

func editFileFailureHint(args map[string]interface{}) string {
	path := strings.TrimSpace(fmt.Sprint(args["path"]))
	if path == "" {
		return "Hint: read_file the full file once (no offset/limit), then edit_file with an exact old_snippet from that read."
	}
	return fmt.Sprintf(
		"Hint: read_file %q once without offset/limit, then edit_file with an exact old_snippet — avoid sweeping offset variants.",
		path,
	)
}
