package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-runewidth"
	"github.com/zayeagle/omnidev-agent/internal/config"
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestBuildTViewInputBox_WorkingModePreservesRightBorder(t *testing.T) {
	for _, width := range []int{80, 100, 120} {
		width := width
		t.Run(fmt.Sprintf("w=%d", width), func(t *testing.T) {
			m := &model{
				width:  width,
				height: 30,
				cfg:    &config.Config{Model: "deepseek/deepseek-v4-pro"},
				turns:  components.NewTurnList(8),
				input:  components.NewInputLine(),
				agentCh: make(chan tea.Msg),
			}
			lines := buildTViewInputBox(m, width, 5)
			for i, line := range clipTViewLineWidths(lines, width) {
				plain := stripTViewTags(line)
				if runewidth.StringWidth(plain) != width {
					t.Fatalf("line %d width=%d want %d: %q", i, runewidth.StringWidth(plain), width, plain)
				}
				if !strings.HasSuffix(plain, "╮") && !strings.HasSuffix(plain, "╯") && !strings.HasSuffix(plain, "│") {
					t.Fatalf("line %d missing right border: %q", i, plain)
				}
			}
		})
	}
}

func TestBuildTViewInputBox_HasBorderAndCursor(t *testing.T) {
	m := &model{
		width:  80,
		height: 24,
		cfg:    &config.Config{Model: "test"},
		turns:  components.NewTurnList(8),
		input:  components.NewInputLine(),
	}
	m.input.Insert('h')
	m.input.Insert('i')

	lines := buildTViewInputBox(m, 80, 5)
	joined := strings.Join(lines, "\n")
	plain := stripTViewTags(joined)
	if !strings.Contains(plain, "╭") || !strings.Contains(plain, "╰") {
		t.Fatalf("missing box border:\n%s", plain)
	}
	if !strings.Contains(plain, "│") {
		t.Fatalf("missing side border:\n%s", plain)
	}
	if !strings.Contains(plain, "→ hi") {
		t.Fatalf("missing input text:\n%s", plain)
	}
	if !strings.Contains(joined, "▌") {
		t.Fatalf("missing cursor block:\n%s", joined)
	}
	if strings.Contains(joined, "#4B5563") {
		t.Fatal("cursor must not use gray background color tag")
	}
}

func TestAssembleTViewFrame_InputBoxBorder(t *testing.T) {
	m := &model{
		width:  100,
		height: 30,
		cfg:    &config.Config{Model: "test-model"},
		turns:  components.NewTurnList(20),
		input:  components.NewInputLine(),
	}
	frame := stripTViewTags(assembleTViewFrame(m))
	if !strings.Contains(frame, "╭") || !strings.Contains(frame, "INPUT") {
		t.Fatalf("expected input section with border:\n%s", frame)
	}
}
