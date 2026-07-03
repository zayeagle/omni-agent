package agent

import (
	"regexp"
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/llm"
	"github.com/zayeagle/omnidev-agent/internal/tools"
)

var fenceRE = regexp.MustCompile("(?s)```(?:[a-zA-Z0-9_+-]*)?\n(.*?)```")

// repairToolCalls fills missing write_file / edit_file args from assistant text or prior context.
func (a *Agent) repairToolCalls(calls []llm.ToolCall, assistantContent string) {
	for i := range calls {
		switch calls[i].Name {
		case "write_file":
			a.repairWriteFileCall(&calls[i], assistantContent)
		case "edit_file":
			a.repairEditFileCall(&calls[i])
		}
	}
}

func (a *Agent) repairWriteFileCall(tc *llm.ToolCall, assistantContent string) {
	args := tools.NormalizeToolArgs(tc.Name, tc.Arguments)
	if tools.MissingArgsError(tc.Name, args, "path", "content") == "" {
		return
	}
	path := strings.TrimSpace(tools.StringArg(args, "path"))
	content := strings.TrimSpace(tools.StringArg(args, "content"))

	if path == "" {
		if p, ok := a.inferWritePath(); ok {
			path = p
		}
	}
	if content == "" {
		content = extractFencedCode(assistantContent)
	}
	if path != "" && content != "" {
		tc.Arguments = map[string]interface{}{"path": path, "content": content}
	}
}

func (a *Agent) repairEditFileCall(tc *llm.ToolCall) {
	args := tools.NormalizeToolArgs(tc.Name, tc.Arguments)
	if tools.MissingArgsError(tc.Name, args, "path", "old_snippet") == "" {
		return
	}
	path := strings.TrimSpace(tools.StringArg(args, "path"))
	if path == "" {
		if p, ok := a.inferWritePath(); ok {
			tc.Arguments = map[string]interface{}{
				"path":        p,
				"old_snippet": tools.StringArg(args, "old_snippet"),
				"new_snippet": tools.StringArg(args, "new_snippet"),
			}
		}
	}
}

func (a *Agent) inferWritePath() (string, bool) {
	if _, rel, ok := singleFileWorkspaceDir(a.outputDir, a.resolveVerifyDir()); ok {
		return rel, true
	}
	return "", false
}

func extractFencedCode(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	m := fenceRE.FindStringSubmatch(s)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(m[1])
}
