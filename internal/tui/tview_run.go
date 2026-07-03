package tui

import (
	"fmt"
	"os"
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

type tviewApp struct {
	opts RunOptions
	m    *model
	app  *tview.Application
	view *tview.TextView
}

func runTView(opts RunOptions) error {
	a := &tviewApp{
		opts: opts,
		m:    newModel(opts.Agent, opts.Config, opts.Guard, opts.SessionStore, opts.Version, opts.BuildTime),
	}
	return a.run()
}

func (a *tviewApp) run() error {
	ensureTermEnv()
	w, h := seedTerminalSize()
	a.m.width, a.m.height = w, h

	restoreIO := silenceStderrDuringTUI()
	defer restoreIO()

	a.app = tview.NewApplication()
	if screen, err := openTViewScreen(); err == nil {
		a.app.SetScreen(screen)
	}

	// Single full-frame TextView — same row layout as bubbletea assembleFrame().
	// Flex multi-pane layout failed to paint on WSL (0-height rects / missing borders).
	a.view = tview.NewTextView()
	a.view.SetDynamicColors(true).
		SetWrap(false).
		SetScrollable(false).
		SetTextColor(tcell.ColorDefault).
		SetBackgroundColor(tcell.ColorDefault)

	a.app.SetBeforeDrawFunc(func(screen tcell.Screen) bool {
		rw, rh := screen.Size()
		w, h := clampTViewTerminalSize(rw, rh)
		a.m.width, a.m.height = w, h
		a.paint()
		return false
	})

	a.paint()

	a.app.SetRoot(a.view, true)
	a.app.SetInputCapture(a.captureKey)

	if cmd := a.m.Init(); cmd != nil {
		pumpCmd(cmd, a.postMsg)
	}

	if err := a.app.Run(); err != nil {
		restoreIO()
		fmt.Fprintf(os.Stderr, "tview: %v\n", err)
		return err
	}
	return nil
}

// postMsg must use QueueUpdateDraw — QueueUpdate alone does NOT refresh the screen.
// Never call QueueUpdateDraw synchronously from captureKey (deadlocks the event loop).
func (a *tviewApp) postMsg(msg tea.Msg) {
	if msg == nil || a.app == nil {
		return
	}
	go a.app.QueueUpdateDraw(func() {
		a.dispatchMsg(msg)
	})
}

func (a *tviewApp) dispatchMsg(msg tea.Msg) {
	nm, cmd := a.m.Update(msg)
	a.m = nm.(*model)
	if a.m.quitting {
		a.app.Stop()
		return
	}
	pumpCmd(cmd, a.postMsg)
}

func (a *tviewApp) paint() {
	text := assembleTViewFrame(a.m)
	if strings.TrimSpace(stripTViewTags(text)) == "" {
		w, _ := a.m.viewDimensions()
		text = tviewBootstrapText(w)
	}
	a.view.SetText(text)
}

func tviewBootstrapText(width int) string {
	if width < 20 {
		width = 80
	}
	var b strings.Builder
	b.WriteString(tviewRegionDivider(width, "header"))
	b.WriteString("\n")
	b.WriteString(tviewEscape("omnidev-agent\nTerminal coding agent"))
	b.WriteString("\n")
	b.WriteString(tviewRegionDivider(width, "conversation"))
	b.WriteString("\n")
	b.WriteString(tviewEscape("(no messages yet)"))
	b.WriteString("\n")
	b.WriteString(tviewRegionDivider(width, "input"))
	b.WriteString("\n")
	b.WriteString(tviewBoxTop(width))
	b.WriteString("\n")
	inner := padPlainDisplayWidth("→ Type a message", width-4)
	b.WriteString(tviewBoxRow(tviewLineWithCursor(inner, 2)))
	b.WriteString("\n")
	b.WriteString(tviewBoxBottom(width))
	b.WriteString("\n")
	b.WriteString(tviewRegionDivider(width, "footer"))
	b.WriteString("\n")
	b.WriteString(tviewEscape("TUI: "))
	b.WriteString(tviewEscape(BackendLabel(ActiveBackend())))
	b.WriteString(tviewEscape(" · Ctrl+T switch"))
	return b.String()
}

func tviewPlain(s string) string {
	return components.StripANSI(s)
}

func (a *tviewApp) captureKey(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() == tcell.KeyCtrlT {
		RequestBackendSwitch(ToggleBackend(ActiveBackend()))
		a.m.persistActiveSession()
		a.app.Stop()
		return nil
	}
	if event.Key() == tcell.KeyCtrlC || (event.Key() == tcell.KeyRune && event.Rune() == 3) {
		a.postMsg(tea.KeyMsg{Type: tea.KeyCtrlC})
		return nil
	}
	if km := tcellToTeaKey(event); km.Type != 0 {
		a.postMsg(km)
	}
	return nil
}

func tcellToTeaKey(event *tcell.EventKey) tea.KeyMsg {
	switch event.Key() {
	case tcell.KeyCtrlC:
		return tea.KeyMsg{Type: tea.KeyCtrlC}
	case tcell.KeyCtrlY:
		return tea.KeyMsg{Type: tea.KeyCtrlY}
	case tcell.KeyEnter:
		return tea.KeyMsg{Type: tea.KeyEnter}
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		return tea.KeyMsg{Type: tea.KeyBackspace}
	case tcell.KeyDelete:
		return tea.KeyMsg{Type: tea.KeyDelete}
	case tcell.KeyTab:
		return tea.KeyMsg{Type: tea.KeyTab}
	case tcell.KeyEsc:
		return tea.KeyMsg{Type: tea.KeyEsc}
	case tcell.KeyUp:
		return tea.KeyMsg{Type: tea.KeyUp}
	case tcell.KeyDown:
		return tea.KeyMsg{Type: tea.KeyDown}
	case tcell.KeyLeft:
		return tea.KeyMsg{Type: tea.KeyLeft}
	case tcell.KeyRight:
		return tea.KeyMsg{Type: tea.KeyRight}
	case tcell.KeyHome:
		return tea.KeyMsg{Type: tea.KeyHome}
	case tcell.KeyEnd:
		return tea.KeyMsg{Type: tea.KeyEnd}
	case tcell.KeyPgUp:
		return tea.KeyMsg{Type: tea.KeyPgUp}
	case tcell.KeyPgDn:
		return tea.KeyMsg{Type: tea.KeyPgDown}
	case tcell.KeyRune:
		r := event.Rune()
		if r == 3 {
			return tea.KeyMsg{Type: tea.KeyCtrlC}
		}
		if r == ' ' {
			return tea.KeyMsg{Type: tea.KeySpace}
		}
		if r != 0 && unicode.IsPrint(r) {
			return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
		}
	}
	return tea.KeyMsg{}
}
