package tools

import (
	"fmt"
	"sort"
	"strings"
)

// NormalizeToolArgs coerces LLM tool arguments to the canonical schema (aliases, nested maps).
func NormalizeToolArgs(toolName string, args map[string]interface{}) map[string]interface{} {
	out := cloneArgs(args)
	unwrapNestedArgs(out)

	switch toolName {
	case "write_file":
		aliasString(out, "path", "file", "file_path", "filepath", "filename", "target", "name")
		aliasString(out, "content", "text", "body", "data", "file_content", "contents")
	case "edit_file":
		aliasString(out, "path", "file", "file_path", "filepath", "filename", "target")
		aliasString(out, "old_snippet", "old", "old_string", "search", "find")
		aliasString(out, "new_snippet", "new", "new_string", "replace", "replacement")
	case "read_file", "delete_file":
		aliasString(out, "path", "file", "file_path", "filepath", "filename")
	case "search_code":
		aliasString(out, "query", "pattern", "keyword", "search")
	case "shell_exec":
		aliasString(out, "cmd", "command", "script")
	}
	return out
}

func cloneArgs(args map[string]interface{}) map[string]interface{} {
	if args == nil {
		return map[string]interface{}{}
	}
	out := make(map[string]interface{}, len(args))
	for k, v := range args {
		out[k] = v
	}
	return out
}

func unwrapNestedArgs(args map[string]interface{}) {
	for _, key := range []string{"arguments", "parameters", "params", "input"} {
		nested, ok := args[key].(map[string]interface{})
		if !ok {
			continue
		}
		for k, v := range nested {
			if _, exists := args[k]; !exists {
				args[k] = v
			}
		}
		delete(args, key)
	}
}

func aliasString(args map[string]interface{}, canonical string, aliases ...string) {
	if stringArg(args, canonical) != "" {
		return
	}
	for _, a := range aliases {
		if s := stringArg(args, a); s != "" {
			args[canonical] = s
			return
		}
	}
}

func stringArg(args map[string]interface{}, key string) string {
	if args == nil {
		return ""
	}
	v, ok := args[key]
	if !ok || v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case []byte:
		return strings.TrimSpace(string(x))
	default:
		s := strings.TrimSpace(fmt.Sprint(v))
		if s == "<nil>" {
			return ""
		}
		return s
	}
}

// StringArg is the exported alias for stringArg.
func StringArg(args map[string]interface{}, key string) string {
	return stringArg(args, key)
}

// MissingArgsError builds a tool result error listing missing required fields and received keys.
func MissingArgsError(toolName string, args map[string]interface{}, required ...string) string {
	var missing []string
	for _, r := range required {
		if stringArg(args, r) == "" {
			missing = append(missing, r)
		}
	}
	if len(missing) == 0 {
		return ""
	}
	keys := argKeys(args)
	switch toolName {
	case "write_file":
		return fmt.Sprintf(
			"missing required argument(s) %s for write_file (received keys: %s). "+
				"You MUST pass path and content inside the tool_call JSON, not only in assistant text. "+
				`Example: {"path":"deliverables/snake-game/index.html","content":"..."}`,
			missing, keys,
		)
	case "edit_file":
		return fmt.Sprintf(
			"missing required argument(s) %s for edit_file (received keys: %s). "+
				`Example: {"path":"main.go","old_snippet":"exact text","new_snippet":"replacement"}`,
			missing, keys,
		)
	default:
		return fmt.Sprintf("missing required argument(s) %s for %s (received keys: %s)", missing, toolName, keys)
	}
}

func argKeys(args map[string]interface{}) string {
	if len(args) == 0 {
		return "(none)"
	}
	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, ", ")
}
