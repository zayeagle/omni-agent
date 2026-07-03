package tui

import "testing"

func TestWheelMouseEnabled_Default(t *testing.T) {
	t.Setenv("OMNIDEV_NO_MOUSE", "")
	t.Setenv("OMNIDEV_MOUSE", "")
	t.Setenv("OMNIDEV_MOUSE_SCROLL", "")
	if wheelMouseEnabled() {
		t.Fatal("wheel mouse should be off by default for terminal text selection")
	}
	if cellMouseEnabled() {
		t.Fatal("cell mouse should be off by default")
	}
}

func TestWheelMouseEnabled_ScrollEnv(t *testing.T) {
	t.Setenv("OMNIDEV_NO_MOUSE", "")
	t.Setenv("OMNIDEV_MOUSE", "")
	t.Setenv("OMNIDEV_MOUSE_SCROLL", "1")
	if !wheelMouseEnabled() {
		t.Fatal("OMNIDEV_MOUSE_SCROLL=1 should enable wheel mouse")
	}
}

func TestWheelMouseEnabled_CellMode(t *testing.T) {
	t.Setenv("OMNIDEV_MOUSE", "cell")
	if wheelMouseEnabled() {
		t.Fatal("wheel-only mode should be off when OMNIDEV_MOUSE=cell")
	}
	if !cellMouseEnabled() {
		t.Fatal("cell mouse should be on when OMNIDEV_MOUSE=cell")
	}
}

func TestWheelMouseEnabled_Disabled(t *testing.T) {
	t.Setenv("OMNIDEV_NO_MOUSE", "1")
	if wheelMouseEnabled() || cellMouseEnabled() {
		t.Fatal("mouse should be fully disabled")
	}
}
