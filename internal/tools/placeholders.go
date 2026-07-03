package tools

import "strings"

// IsPlaceholderWriteContent reports content that must not be written to disk — typically
// context-slim placeholders the model echoed from conversation history.
func IsPlaceholderWriteContent(content string) bool {
	content = strings.TrimSpace(content)
	if content == "" {
		return false
	}
	lower := strings.ToLower(content)
	if strings.Contains(lower, "written via tool") {
		return true
	}
	if strings.HasPrefix(content, "[omitted ") && strings.Contains(lower, "chars") {
		return true
	}
	if strings.Contains(lower, "content omitted from history") {
		return true
	}
	if strings.Contains(lower, "do not paste") && strings.Contains(lower, "placeholder") {
		return true
	}
	return false
}
