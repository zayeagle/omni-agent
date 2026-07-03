package components

import "regexp"

var (
	ansiCSIEscape = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)
	ansiSS3Escape = regexp.MustCompile(`\x1b[=>]?[\(\)][0-9;?]*[ -/]*[@-~]`)
)

// StripANSI removes terminal color/style/mode sequences from rendered TUI lines.
func StripANSI(s string) string {
	s = ansiCSIEscape.ReplaceAllString(s, "")
	s = ansiSS3Escape.ReplaceAllString(s, "")
	return s
}
