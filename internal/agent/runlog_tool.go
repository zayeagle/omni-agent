package agent

import (
	"fmt"
	"sort"
	"strings"
)

// logToolFailure writes the full tool error to the run log (no truncation).
func (a *Agent) logToolFailure(category, toolName string, args map[string]interface{}, err string) {
	if a == nil || strings.TrimSpace(err) == "" {
		return
	}
	a.logRun(category, "tool=%s args=%s err=%s", toolName, SummarizeToolArgsForLog(toolName, args), flattenLogError(err))
}

func flattenLogError(err string) string {
	err = strings.TrimSpace(err)
	if err == "" {
		return ""
	}
	return strings.ReplaceAll(err, "\n", " | ")
}

// summarizeToolErrorForTurnLog keeps turn summary lines compact while logToolFailure holds full detail.
func summarizeToolErrorForTurnLog(err string) string {
	err = strings.TrimSpace(err)
	if err == "" {
		return "failed"
	}
	if idx := strings.Index(err, "\n"); idx > 0 {
		err = strings.TrimSpace(err[:idx])
	}
	const p = "BLOCKED: "
	if strings.HasPrefix(err, p) {
		err = strings.TrimSpace(err[len(p):])
	}
	return truncateForDigest(err, 160)
}

// formatToolArgsDiag summarizes received argument keys and payload sizes for guard logs.
func formatToolArgsDiag(args map[string]interface{}) string {
	if args == nil {
		return "keys=[]"
	}
	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		v := args[k]
		switch k {
		case "content", "old_snippet", "new_snippet", "cmd":
			s := fmt.Sprint(v)
			parts = append(parts, fmt.Sprintf("%s_len=%d", k, len(s)))
		default:
			parts = append(parts, fmt.Sprintf("%s=%v", k, v))
		}
	}
	return "received {" + strings.Join(parts, " ") + "}"
}
