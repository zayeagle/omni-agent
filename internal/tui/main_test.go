package tui

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	_ = os.Setenv("OMNIDEV_NO_IDE_TERM_ADJUST", "1")
	_ = os.Setenv("OMNIDEV_FORCE_REPAINT", "0")
	_ = os.Setenv("TERM_PROGRAM", "xterm")
	_ = os.Setenv("CURSOR_TRACE_ID", "")
	_ = os.Setenv("WSL_DISTRO_NAME", "")
	_ = os.Setenv("WSLENV", "")
	os.Exit(m.Run())
}
