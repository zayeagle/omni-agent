package components

import (
	"strings"
	"testing"
)

func TestCompletionPanelLayout_FilesChangedAndDividers(t *testing.T) {
	tn := NewTurn(1, "optimize snake")
	tn.RecordFileChange(FileChange{Path: "deliverables/snake-game/snake.py", Added: 782, Removed: 526})
	tn.SetCompletion("Task done with optimizations.", "/tmp/snake-game")
	panel := CompletionPanelLayout(tn, 100)
	body := StripANSI(strings.Join(panel.Lines, "\n"))
	if !strings.Contains(body, CompletionSectionDivider) {
		t.Fatalf("expected section divider: %q", body)
	}
	if !strings.Contains(body, "Files changed") {
		t.Fatalf("files section missing: %q", body)
	}
	if !strings.Contains(body, "snake.py") || !strings.Contains(body, "+782") || !strings.Contains(body, "-526") {
		t.Fatalf("file row missing path/stats: %q", body)
	}
	if !strings.Contains(body, "Project location") || !strings.Contains(body, "/tmp/snake-game") {
		t.Fatalf("project section missing: %q", body)
	}
	idxSummary := strings.Index(body, "Summary")
	idxFiles := strings.Index(body, "Files changed")
	idxProject := strings.Index(body, "Project location")
	if idxSummary < 0 || idxFiles < idxSummary || idxProject < idxFiles {
		t.Fatalf("section order wrong: %q", body)
	}
}

func TestCompletionPanelLayout_NoDuplicateFilesInTranscript(t *testing.T) {
	tn := NewTurn(1, "x")
	tn.RecordFileChange(FileChange{Path: "a.go", Added: 3})
	tn.SetCompletion("done", "/tmp")
	tn.MarkDone()
	lines := tn.render(80, false, false)
	body := StripANSI(strings.Join(lines, "\n"))
	if strings.Contains(body, "Files changed") {
		t.Fatalf("file changes should only appear in completion panel: %q", body)
	}
}
