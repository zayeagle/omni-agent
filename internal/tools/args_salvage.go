package tools

import (
	"encoding/json"
	"regexp"
	"strings"
)

var jsonPathFieldRe = regexp.MustCompile(`"path"\s*:\s*"((?:\\.|[^"\\])*)"`)

// SalvageWriteFileArgs recovers path/content from malformed tool-call JSON (truncated or invalid escapes).
func SalvageWriteFileArgs(raw string) map[string]interface{} {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var partial struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal([]byte(raw), &partial); err == nil {
		if partial.Path != "" && partial.Content != "" {
			return map[string]interface{}{"path": partial.Path, "content": partial.Content}
		}
	}
	path := extractJSONPathField(raw)
	if path == "" {
		return nil
	}
	content := extractJSONContentField(raw)
	if content == "" {
		return map[string]interface{}{"path": path}
	}
	return map[string]interface{}{"path": path, "content": content}
}

func extractJSONPathField(raw string) string {
	m := jsonPathFieldRe.FindStringSubmatch(raw)
	if len(m) < 2 {
		return ""
	}
	return unescapeJSONString(m[1])
}

func extractJSONContentField(raw string) string {
	idx := strings.Index(raw, `"content"`)
	if idx < 0 {
		return ""
	}
	rest := strings.TrimLeft(raw[idx+len(`"content"`):], ": \t\n\r")
	if len(rest) == 0 || rest[0] != '"' {
		return ""
	}
	return unescapeJSONString(scanJSONString(rest[1:]))
}

func scanJSONString(s string) string {
	var b strings.Builder
	escaped := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if escaped {
			b.WriteByte(c)
			escaped = false
			continue
		}
		switch c {
		case '\\':
			escaped = true
		case '"':
			return b.String()
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func unescapeJSONString(s string) string {
	if s == "" {
		return ""
	}
	var out string
	if err := json.Unmarshal([]byte(`"`+strings.ReplaceAll(s, `"`, `\"`)+`"`), &out); err == nil {
		return out
	}
	// Fallback: best-effort for already-unescaped fragments.
	return strings.ReplaceAll(s, `\"`, `"`)
}
