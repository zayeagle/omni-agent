package tui

import (
	"io"
	"log"
	"os"
	"strings"
)

// Fixed flex row budgets (include tview borders). Never remount after startup —
// agent start used to Clear()+remount and collapse the transcript to 0 rows.
const (
	tviewHeaderRows = 5
	tviewInputRows  = 5
	tviewFooterRows = 7
	tviewMinScroll  = 8
)

// silenceStderrDuringTUI prevents log/stderr writes from corrupting the tcell
// screen buffer while tview owns the terminal (see tview Application.Run docs).
func silenceStderrDuringTUI() (restore func()) {
	stderr := os.Stderr
	logWriter := log.Writer()

	r, w, err := os.Pipe()
	if err != nil {
		return func() {}
	}
	go func() { _, _ = io.Copy(io.Discard, r) }()

	os.Stderr = w
	log.SetOutput(w)

	return func() {
		os.Stderr = stderr
		log.SetOutput(logWriter)
		_ = w.Close()
	}
}

// tviewScrollHeight is the transcript line budget for ViewScroll clipping.
func tviewScrollHeight(termH int) int {
	if termH < 10 {
		termH = 24
	}
	scrollH := termH - tviewHeaderRows - tviewInputRows - tviewFooterRows
	if scrollH < tviewMinScroll {
		return tviewMinScroll
	}
	return scrollH
}

// computeTViewPaneSizes allocates flex row heights from the real terminal size
// and actual chrome text. bubbletea's chromeBudget can exceed the terminal during
// agent runs; tview must cap chrome rows so the transcript never collapses to 0.
func computeTViewPaneSizes(termH, headerH int, inputText, footerText string) (scrollH, inputH, footerH int) {
	if termH < 10 {
		termH = 24
	}
	if headerH < 3 {
		headerH = 3
	}

	inputH = visualLineCount(inputText)
	if inputH < 3 {
		inputH = 3
	}
	footerH = visualLineCount(footerText)
	if footerH < 2 {
		footerH = 2
	}

	const minScroll = 5
	chromeH := inputH + footerH
	maxChrome := termH - headerH - minScroll
	if maxChrome < 4 {
		maxChrome = 4
	}
	if chromeH > maxChrome {
		footerH = maxChrome - inputH
		if footerH < 2 {
			footerH = 2
			inputH = maxChrome - footerH
			if inputH < 3 {
				inputH = 3
				footerH = maxChrome - inputH
				if footerH < 2 {
					footerH = 2
				}
			}
		}
	}

	scrollH = termH - headerH - inputH - footerH
	if scrollH < minScroll {
		scrollH = minScroll
	}
	return scrollH, inputH, footerH
}

func clipTextLines(text string, maxLines int) string {
	if maxLines < 1 {
		return ""
	}
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	return strings.Join(lines, "\n")
}
