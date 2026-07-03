package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/config"
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestComputeTViewBandLayout_AdaptsToHeight(t *testing.T) {
	setActiveBackend(BackendTView)
	m := &model{
		width: 100,
		cfg:   &config.Config{Model: "test"},
		turns: components.NewTurnList(8),
		input: components.NewInputLine(),
	}
	for _, h := range []int{20, 24, 30, 40, 50} {
		m.height = h
		layout := m.computeTViewBandLayout()
		if got := tviewFrameLineBudget(layout); got != h {
			t.Fatalf("height=%d budget=%d layout=%+v", h, got, layout)
		}
		if layout.scrollH < tviewMinContentRows {
			t.Fatalf("height=%d scroll too small: %d", h, layout.scrollH)
		}
	}
}

func TestAssembleTViewFrame_FixedBandsOnResize(t *testing.T) {
	setActiveBackend(BackendTView)
	m := &model{
		width:  108,
		cfg:    &config.Config{Model: "test-model"},
		turns:  components.NewTurnList(20),
		input:  components.NewInputLine(),
	}
	turn := m.turns.AddTurn(1, "build snake")
	for i := 0; i < 120; i++ {
		turn.AppendReply(fmt.Sprintf("line %03d with enough text to require scrolling in content band", i))
	}
	turn.FlushReply("")
	turn.SetCompletion("done", "/tmp/snake")

	for _, h := range []int{28, 33, 40} {
		m.height = h
		frame := stripTViewTags(assembleTViewFrame(m))
		lines := strings.Split(strings.TrimRight(frame, "\n"), "\n")
		if len(lines) != h {
			t.Fatalf("height=%d frame lines=%d", h, len(lines))
		}
		for _, label := range []string{"HEADER", "CONVERSATION", "INPUT", "FOOTER"} {
			if !strings.Contains(frame, label) {
				t.Fatalf("height=%d missing %q", h, label)
			}
		}
	}

	m.scrollUp(1000)
	frame := stripTViewTags(assembleTViewFrame(m))
	if !strings.Contains(frame, "HEADER") || !strings.Contains(frame, "FOOTER") || !strings.Contains(frame, "INPUT") {
		t.Fatalf("header/input/footer should stay fixed after scroll:\n%s", tailLines(frame, 8))
	}
}

func TestScrollViewportHeight_TViewUsesContentBand(t *testing.T) {
	setActiveBackend(BackendTView)
	m := &model{width: 100, height: 33, turns: components.NewTurnList(8), input: components.NewInputLine()}
	want := m.computeTViewBandLayout().scrollH
	if got := m.scrollViewportHeight(); got != want {
		t.Fatalf("scrollViewportHeight=%d want content band=%d", got, want)
	}
}

func tailLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) <= n {
		return s
	}
	return strings.Join(lines[len(lines)-n:], "\n")
}
