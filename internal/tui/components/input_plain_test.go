package components

import (
	"strings"
	"testing"
)

func TestInputLine_PlainView_EmptyShowsCursorAfterPrompt(t *testing.T) {
	il := NewInputLine()
	pv := il.PlainView(false, false, 80)
	if !pv.ShowCursor {
		t.Fatal("expected cursor on empty input")
	}
	if pv.CursorRow != 0 || pv.CursorCol != 2 {
		t.Fatalf("cursor at row=%d col=%d, want 0,2", pv.CursorRow, pv.CursorCol)
	}
}

func TestInputLine_PlainView_TypedTextCursorPosition(t *testing.T) {
	il := NewInputLine()
	il.Insert('h')
	il.Insert('i')
	pv := il.PlainView(false, false, 80)
	if !pv.ShowCursor {
		t.Fatal("expected cursor")
	}
	if !strings.Contains(pv.Lines[0], "→ hi") {
		t.Fatalf("line = %q", pv.Lines[0])
	}
}

func TestInputLine_PlainView_DisabledHidesCursor(t *testing.T) {
	il := NewInputLine()
	pv := il.PlainView(true, false, 80)
	if pv.ShowCursor {
		t.Fatal("disabled input should not show cursor")
	}
}
