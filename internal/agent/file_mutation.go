package agent

import (
	"fmt"
	"os"
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/llm"
	"github.com/zayeagle/omnidev-agent/internal/tools"
)

// executeMemoryFirstMutation updates in-memory file content synchronously, then persists to disk asynchronously.
func (a *Agent) executeMemoryFirstMutation(tc llm.ToolCall) *tools.Result {
	args := tools.NormalizeToolArgs(tc.Name, tc.Arguments)
	switch tc.Name {
	case "write_file":
		if msg := tools.MissingArgsError(tc.Name, args, "path", "content"); msg != "" {
			return tools.ErrResult(msg)
		}
		path := stringArg(args, "path")
		lock := a.pathLockForMutation(path)
		lock.Lock()
		content := stringArg(args, "content")
		newBytes, msg, err := tools.PrepareWrite(path, content)
		if err != nil {
			lock.Unlock()
			return tools.ErrResult(err.Error())
		}
		n := a.setFileContentInMemory(path, newBytes)
		lock.Unlock()
		a.logRun("file_mem", "MEM-SET path=%s bytes=%d via=write_file", path, n)
		a.queueFilePersist(path, newBytes)
		return tools.OkResult(msg)
	case "edit_file":
		if msg := tools.MissingArgsError(tc.Name, args, "path", "old_snippet"); msg != "" {
			return tools.ErrResult(msg)
		}
		path := stringArg(args, "path")
		lock := a.pathLockForMutation(path)
		lock.Lock()
		oldSnippet := stringArg(args, "old_snippet")
		newSnippet := stringArg(args, "new_snippet")
		current, err := a.fileBytesForMutation(path)
		if err != nil {
			lock.Unlock()
			return tools.ErrResult(err.Error())
		}
		newBytes, err := tools.ApplyEdit(current, oldSnippet, newSnippet)
		if err != nil {
			lock.Unlock()
			return tools.ErrResult(err.Error())
		}
		n := a.setFileContentInMemory(path, newBytes)
		lock.Unlock()
		a.logRun("file_mem", "MEM-SET path=%s bytes=%d via=edit_file", path, n)
		a.queueFilePersist(path, newBytes)
		added, removed := tools.SnippetLineChange(oldSnippet, newSnippet)
		return tools.OkResult(tools.FormatChange("edited", path, added, removed))
	default:
		return nil
	}
}

func (a *Agent) fileBytesForMutation(path string) ([]byte, error) {
	if cache := a.effectiveReadCache(); cache != nil {
		if s, ok := cache.contentForPath(path); ok && s != "" {
			return []byte(s), nil
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func stringArg(args map[string]interface{}, key string) string {
	return strings.TrimSpace(fmt.Sprint(args[key]))
}
