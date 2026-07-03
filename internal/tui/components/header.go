package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/zayeagle/omnidev-agent/internal/version"
)

var (
	headerTitleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E5E7EB"))
	headerHintStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280"))
)

const agentTagline = "Terminal coding agent — read docs, write code, run tools (with approval)."

// HeaderInfo holds build metadata shown at the top of the TUI.
type HeaderInfo struct {
	Version    string
	BuildTime  string
	AgentState string // live agent state badge (Thinking, Executing, …)
	Model      string
}

// AgentHeader renders the top banner with width-aware wrapping.
func AgentHeader(info HeaderInfo, width int) string {
	lines := AgentHeaderPlain(info, width)
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

// AgentHeaderPlain returns unstyled header lines (visible in all terminals).
// 3-line layout: title, tagline, version+build.
func AgentHeaderPlain(info HeaderInfo, width int) []string {
	if width < 20 {
		width = 80
	}
	ver := version.Display(info.Version)
	buildTime := strings.TrimSpace(info.BuildTime)
	if buildTime == "" {
		buildTime = "unknown"
	}
	line1 := "omnidev-agent"
	line2 := agentTagline
	line3 := "Version " + ver + " · Built " + buildTime
	var lines []string
	lines = append(lines, WrapDisplayWidth(line1, width)...)
	lines = append(lines, WrapDisplayWidth(line2, width)...)
	lines = append(lines, WrapDisplayWidth(line3, width)...)
	return lines
}

// AgentHeaderLines returns styled header lines for layout height calculation.
// 3-line layout: title (bold), tagline (dim), version+build (dim).
func AgentHeaderLines(info HeaderInfo, width int) []string {
	if width < 20 {
		width = 80
	}
	ver := version.Display(info.Version)
	buildTime := strings.TrimSpace(info.BuildTime)
	if buildTime == "" {
		buildTime = "unknown"
	}

	line1 := "omnidev-agent"
	line2 := agentTagline
	line3 := "Version " + ver + " · Built " + buildTime
	var lines []string
	lines = append(lines, styledWrapLines(headerTitleStyle, line1, width)...)
	lines = append(lines, styledWrapLines(headerHintStyle, line2, width)...)
	lines = append(lines, styledWrapLines(headerHintStyle, line3, width)...)
	return lines
}

// HeaderLineCount returns how many terminal rows the header occupies at width.
func HeaderLineCount(info HeaderInfo, width int) int {
	n := len(AgentHeaderPlain(info, width))
	if n == 0 {
		return 1
	}
	return n
}

func styledWrapLines(style lipgloss.Style, text string, width int) []string {
	wrapped := WrapDisplayWidth(text, width)
	if len(wrapped) == 0 {
		return nil
	}
	out := make([]string, len(wrapped))
	for i, line := range wrapped {
		out[i] = style.Render(line)
	}
	return out
}

// FormatBuildTime normalizes build timestamps for display.
func FormatBuildTime(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "unknown" {
		return "unknown"
	}
	return raw
}

// HeaderInfoLabel returns a one-line summary for --version style output.
func HeaderInfoLabel(info HeaderInfo) string {
	return version.Display(info.Version) + " built " + FormatBuildTime(info.BuildTime)
}
