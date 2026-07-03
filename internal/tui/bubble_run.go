package tui

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func runBubbleTea(opts RunOptions) error {
	var progOpts []tea.ProgramOption
	if TUIMode() == "alt" {
		progOpts = append(progOpts, tea.WithAltScreen())
	}
	progOpts = append(progOpts, MouseProgramOptions()...)
	progOpts = append(progOpts, tea.WithFilter(WindowSizeFilter()))

	p := tea.NewProgram(New(opts.Agent, opts.Config, opts.Guard, opts.SessionStore, opts.Version, opts.BuildTime), progOpts...)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		fmt.Fprintln(os.Stderr)
		fmt.Fprintln(os.Stderr, "💡 TUI failed to start. Use headless mode:")
		fmt.Fprintln(os.Stderr, "       omnidev-agent -p \"your task here\"")
		return err
	}
	return nil
}
