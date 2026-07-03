package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/agent"
	"github.com/zayeagle/omnidev-agent/internal/config"
	"github.com/zayeagle/omnidev-agent/internal/permissions"
	"github.com/zayeagle/omnidev-agent/internal/runlog"
	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

func TestViewLineCount_ExactlyTerminalHeight(t *testing.T) {
	m := &model{
		width:  80,
		height: 24,
		cfg:    &config.Config{Model: "deepseek/deepseek-v4-pro", Provider: "deepseek"},
		turns:  components.NewTurnList(20),
		input:  components.NewInputLine(),
	}

	turn := m.turns.AddTurn(1, "implement a python snake game")
	for i := 0; i < 80; i++ {
		turn.AppendReply(fmt.Sprintf("assistant output line %d with some extra text for wrapping", i))
	}
	turn.FlushReply("")
	turn.Tasks = []*components.TaskEntry{
		{ID: "1", Description: "implement snake in python", Status: components.StatusSuccess},
		{ID: "2", Description: "verify: confirm deliverables", Status: components.StatusFailed, Result: "context canceled"},
	}
	turn.SetCompletionReport("", "", "sub-task 2: context canceled", false, 1, 2, true, "incomplete")

	for round := 0; round < 20; round++ {
		m.scrollUp(5)
		m.scrollDown(5)
	}
	m.scrollUp(1 << 20)
	for i := 0; i < 10; i++ {
		m.scrollDown(3)
	}

	got := m.viewLineCount()
	wantH := m.effectiveHeight()
	if got != wantH {
		t.Fatalf("after scroll: view uses %d lines, want exactly %d", got, wantH)
	}
	view := m.View()
	if !strings.Contains(view, "→") {
		t.Fatalf("input prompt missing from view")
	}
}

func TestViewWithLogPathAndScroll_KeepsInput(t *testing.T) {
	m := &model{
		width:  80,
		height: 24,
		cfg:    &config.Config{Model: "deepseek/deepseek-v4-pro", Provider: "deepseek"},
		turns:  components.NewTurnList(20),
		input:  components.NewInputLine(),
		agent:  agentWithLogPath(t),
	}
	turn := m.turns.AddTurn(1, "build snake")
	for i := 0; i < 100; i++ {
		turn.AppendReply(fmt.Sprintf("line %03d with extra text for scrolling", i))
	}
	turn.FlushReply("")
	m.scrollUp(30)

	view := m.View()
	if m.viewLineCount() != m.effectiveHeight() {
		t.Fatalf("lines=%d want %d", m.viewLineCount(), m.effectiveHeight())
	}
	if !strings.Contains(view, "→") {
		t.Fatalf("input missing after scroll with log path:\n%s", tail(view, 10))
	}
	if !strings.Contains(view, "omnidev-agent") {
		t.Fatal("header missing")
	}
}

func agentWithLogPath(t *testing.T) *agent.Agent {
	t.Helper()
	log, err := runlog.NewWritable(filepath.Join(t.TempDir(), "omnidev-agent-test.log"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = log.Close() })
	a := agent.New(nil, permissions.NewChecker(true), nil, nil)
	a.SetRunLog(log)
	return a
}

func tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) <= n {
		return s
	}
	return strings.Join(lines[len(lines)-n:], "\n")
}

func TestScrollOnlyAffectsMiddleRegion(t *testing.T) {
	m := &model{
		width:  80,
		height: 18,
		cfg:    &config.Config{Model: "deepseek/deepseek-v4-pro", Provider: "deepseek"},
		turns:  components.NewTurnList(20),
		input:  components.NewInputLine(),
	}
	turn := m.turns.AddTurn(1, "hello")
	for i := 0; i < 120; i++ {
		turn.AppendReply(fmt.Sprintf("scrollable line %03d with padding text", i))
	}
	turn.FlushReply("")

	if m.turns.CoreLineCount() <= m.scrollRegionHeight() {
		t.Fatalf("test setup: need scrollable content (core=%d viewport=%d)",
			m.turns.CoreLineCount(), m.scrollRegionHeight())
	}

	beforeH, beforeM, beforeC := m.frameRegions()
	m.scrollUp(50)
	afterH, afterM, afterC := m.frameRegions()

	if beforeH != afterH {
		t.Fatalf("header changed after scroll\nbefore:\n%s\nafter:\n%s", beforeH, afterH)
	}
	if visualLineCount(beforeC) != visualLineCount(afterC) {
		t.Fatalf("chrome row count changed: before=%d after=%d", visualLineCount(beforeC), visualLineCount(afterC))
	}
	if beforeM == afterM {
		t.Fatal("expected middle region to change after scroll up")
	}
	if !strings.Contains(beforeH, "omnidev-agent") {
		t.Fatal("header missing agent metadata")
	}
	if !strings.Contains(beforeC, "deepseek/deepseek-v4-pro") {
		t.Fatal("chrome missing footer")
	}
}

func TestLayoutWidth_TrustsBubbleTeaSize(t *testing.T) {
	m := &model{
		width:  200,
		height: 27,
		cfg:    &config.Config{Model: "test"},
		turns:  components.NewTurnList(8),
		input:  components.NewInputLine(),
	}
	if got := m.layoutWidth(); got != 200 {
		t.Fatalf("layoutWidth=%d want 200 (trust Bubble Tea reported size)", got)
	}
	view := m.View()
	if !strings.Contains(view, "omnidev-agent") {
		t.Fatal("header missing with wide window width")
	}
}

func TestFreshSession_ShowsHeaderAtHeight27(t *testing.T) {
	m := &model{
		width:  120,
		height: 27,
		cfg:    &config.Config{Model: "deepseek/deepseek-v4-pro", Provider: "deepseek"},
		turns:  components.NewTurnList(8),
		input:  components.NewInputLine(),
	}
	view := m.viewFrame()
	lines := strings.Split(strings.TrimRight(view, "\n"), "\n")
	if len(lines) != m.effectiveHeight() {
		t.Fatalf("lines=%d want effectiveHeight=%d", len(lines), m.effectiveHeight())
	}
	if !strings.Contains(lines[0], "omnidev-agent") {
		t.Fatalf("first line should be header, got %q", lines[0])
	}
	header, _, chrome := m.frameRegions()
	if !strings.Contains(header, "omnidev-agent") {
		t.Fatal("header region missing agent metadata")
	}
	if !strings.Contains(chrome, "Type a message") {
		t.Fatal("chrome missing input prompt")
	}
}

func TestFreshSession_ShowsHeaderBeforeWindowSize(t *testing.T) {
	m := &model{
		width:  0,
		height: 0,
		cfg:    &config.Config{Model: "test-model"},
		turns:  components.NewTurnList(8),
		input:  components.NewInputLine(),
	}
	t.Setenv("COLUMNS", "100")
	t.Setenv("LINES", "27")
	view := m.viewFrame()
	if view == "" {
		t.Fatal("expected view before WindowSizeMsg using env fallback")
	}
	if !strings.Contains(view, "omnidev-agent") {
		t.Fatal("header missing before WindowSizeMsg")
	}
}

func TestTyping_UpdatesChromeOnly(t *testing.T) {
	t.Setenv("OMNIDEV_TUI_MODE", "alt")
	m := &model{
		width:  100,
		height: 27,
		cfg:    &config.Config{Model: "test-model"},
		turns:  components.NewTurnList(8),
		input:  components.NewInputLine(),
	}
	beforeH, beforeM, _ := m.frameRegions()
	m.input.Insert('n')
	m.input.Insert('i')
	afterH, afterM, afterC := m.frameRegions()
	if beforeH != afterH {
		t.Fatal("header changed while typing")
	}
	if beforeM != afterM {
		t.Fatal("middle changed while typing")
	}
	if !strings.Contains(afterC, "ni") {
		t.Fatalf("typed text missing from chrome:\n%s", afterC)
	}
	if strings.Contains(afterC, "Type a message") {
		t.Fatal("placeholder should be replaced after typing")
	}
	view := m.View()
	if strings.Contains(view, "\x1b[2J") {
		t.Fatal("View must not contain erase sequences")
	}
}

func TestEmptySession_HasFixedMiddleBand(t *testing.T) {
	m := &model{
		width:  80,
		height: 24,
		cfg:    &config.Config{Model: "test-model"},
		turns:  components.NewTurnList(8),
		input:  components.NewInputLine(),
	}
	if m.viewLineCount() != m.effectiveHeight() {
		t.Fatalf("empty view lines=%d want %d", m.viewLineCount(), m.effectiveHeight())
	}
	layout := m.computeViewLayout()
	if layout.scrollH < 3 {
		t.Fatalf("scroll band too small: %d", layout.scrollH)
	}
	header, middle, chrome := m.frameRegions()
	if !strings.Contains(header, "omnidev-agent") {
		t.Fatal("missing header")
	}
	if !strings.Contains(chrome, "Type a message") {
		t.Fatal("missing input chrome")
	}
	if strings.TrimSpace(middle) != "" {
		t.Fatalf("expected empty middle band, got %q", middle)
	}
}

// chromeInputPrefix returns the fixed input rows (footer may add scroll hint when scrolled).
func chromeInputPrefix(chrome string) string {
	lines := strings.Split(strings.TrimRight(chrome, "\n"), "\n")
	if len(lines) > 2 {
		lines = lines[:2]
	}
	return strings.Join(lines, "\n")
}
