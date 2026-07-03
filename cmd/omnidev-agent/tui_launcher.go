package main

import (
	"os"

	"github.com/zayeagle/omnidev-agent/internal/agent"
	"github.com/zayeagle/omnidev-agent/internal/config"
	"github.com/zayeagle/omnidev-agent/internal/session"
	"github.com/zayeagle/omnidev-agent/internal/tui"
)

func runTUI(a *agent.Agent, cfg *config.Config, guard *agent.ProjectAwarenessGuard, store *session.Store) {
	if err := tui.Run(tui.RunOptions{
		Agent:        a,
		Config:       cfg,
		Guard:        guard,
		SessionStore: store,
		Version:      appVersion,
		BuildTime:    buildTime,
	}); err != nil {
		os.Exit(1)
	}
}
