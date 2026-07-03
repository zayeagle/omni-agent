package agent

import (
	"fmt"
	"strings"
)

// SummarizeSubTaskFailures formats per sub-task errors for UI and logs.
func SummarizeSubTaskFailures(results []TaskResult) string {
	if len(results) == 0 {
		return ""
	}
	var lines []string
	for _, r := range results {
		if r.Success {
			continue
		}
		err := strings.TrimSpace(r.Error)
		if err == "" {
			if r.Skipped {
				err = "skipped"
			} else {
				err = "failed"
			}
		}
		lines = append(lines, fmt.Sprintf("sub-task %s: %s", r.TaskID, err))
	}
	return strings.Join(lines, "\n")
}

// EnrichFailureReason replaces generic sub-task failure text with concrete errors when available.
func EnrichFailureReason(reason string, results []TaskResult) string {
	detail := SummarizeSubTaskFailures(results)
	if detail == "" {
		return strings.TrimSpace(reason)
	}
	reason = strings.TrimSpace(reason)
	if reason == "" || reason == "one or more sub-tasks failed" {
		return detail
	}
	if strings.Contains(reason, detail) {
		return reason
	}
	return reason + "\n" + detail
}
