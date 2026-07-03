package agent

import (
	"fmt"
	"path/filepath"
	"strings"
)

// guardRedundantRead blocks wasteful paginated reads when the full file is already in shared memory.
func (a *Agent) guardRedundantRead(toolName string, args map[string]interface{}) (string, bool) {
	if toolName != "read_file" {
		return "", true
	}
	path := strings.TrimSpace(fmt.Sprint(args["path"]))
	if path == "" || isFullFileReadArgs(args) {
		return "", true
	}
	cache := a.effectiveReadCache()
	if cache == nil {
		return "", true
	}
	primary, ok := a.singleFilePrimaryPath()
	if !ok || !pathsReferToSameFile(path, primary) {
		return "", true
	}
	content, ok := cache.contentForPath(primary)
	if !ok || content == "" {
		return "", true
	}
	if msg := paginatedReadArgs(args); msg != "" {
		return fmt.Sprintf(
			"BLOCKED: full file already in shared memory — %s; use edit_file or read a ±20 line window around your change only",
			msg,
		), false
	}
	return "", true
}

func paginatedReadArgs(args map[string]interface{}) string {
	offset, limit := 1, 0
	hasOffset, hasLimit := false, false
	if v, ok := args["offset"]; ok {
		offset = argInt(v, 1)
		hasOffset = true
	}
	if v, ok := args["limit"]; ok {
		limit = argInt(v, 0)
		hasLimit = true
	}
	if !hasOffset && !hasLimit {
		return ""
	}
	if hasOffset && offset > 1 {
		return fmt.Sprintf("offset=%d is unnecessary", offset)
	}
	if hasLimit && limit > 0 && limit < 500 {
		return fmt.Sprintf("limit=%d paging is unnecessary", limit)
	}
	return ""
}

func (a *Agent) singleFilePrimaryPath() (string, bool) {
	dir, rel, ok := singleFileWorkspaceDir(a.outputDir, a.resolveVerifyDir())
	if !ok {
		return "", false
	}
	return filepath.Join(dir, rel), true
}

func pathsReferToSameFile(a, b string) bool {
	na := normalizeToolPath(a)
	nb := normalizeToolPath(b)
	return na != "" && na == nb
}
