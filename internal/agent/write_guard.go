package agent

import (
	"fmt"

	"github.com/zayeagle/omnidev-agent/internal/tools"
)

const (
	writeGuardMinFullSize   = 200
	writeGuardRepeatTinyMax = 3
)

// guardWriteFile blocks placeholder echo, missing args, and repeated destructive tiny overwrites.
func (a *Agent) guardWriteFile(args map[string]interface{}) string {
	args = tools.NormalizeToolArgs("write_file", args)
	if msg := tools.MissingArgsError("write_file", args, "path", "content"); msg != "" {
		return "BLOCKED: " + msg
	}
	path := writeGuardStringArg(args, "path")
	content := writeGuardStringArg(args, "content")

	if tools.IsPlaceholderWriteContent(content) {
		return fmt.Sprintf(
			"BLOCKED: content looks like an internal context placeholder, not real file data. "+
				"Call read_file on %q and write the actual file body.",
			path,
		)
	}

	n := len(content)
	if path == "" || n == 0 {
		return ""
	}

	if a.writeGuardPath == path && a.writeGuardLastFull > writeGuardMinFullSize && n < writeGuardMinFullSize {
		a.writeGuardTinyRepeats++
		if a.writeGuardTinyRepeats >= writeGuardRepeatTinyMax {
			return fmt.Sprintf(
				"BLOCKED: %d consecutive tiny overwrites to %q after a full write (%d chars). "+
					"Use read_file to inspect the file; do not overwrite with truncated or placeholder text.",
				a.writeGuardTinyRepeats, path, a.writeGuardLastFull,
			)
		}
	} else if path != a.writeGuardPath || n >= writeGuardMinFullSize {
		a.writeGuardPath = path
		a.writeGuardTinyRepeats = 0
	}
	return ""
}

func (a *Agent) noteWriteFileResult(path, content string, success bool) {
	if !success {
		return
	}
	path = writeGuardStringArg(map[string]interface{}{"path": path}, "path")
	n := len(content)
	if path == "" {
		return
	}
	a.writeGuardPath = path
	if n >= writeGuardMinFullSize {
		a.writeGuardLastFull = n
		a.writeGuardTinyRepeats = 0
	}
}

func (a *Agent) resetWriteGuard() {
	a.writeGuardPath = ""
	a.writeGuardLastFull = 0
	a.writeGuardTinyRepeats = 0
}

func writeGuardStringArg(args map[string]interface{}, key string) string {
	if args == nil {
		return ""
	}
	v, ok := args[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return fmt.Sprint(v)
	}
	return s
}
