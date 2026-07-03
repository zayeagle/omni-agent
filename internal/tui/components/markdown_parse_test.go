package components

import (
	"strings"
	"testing"
)

func TestParseMarkdownBlocks_CodeFence(t *testing.T) {
	blocks := ParseMarkdownBlocks("intro\n```bash\npython main.py\n```\noutro")
	if len(blocks) != 3 {
		t.Fatalf("blocks=%d", len(blocks))
	}
	if blocks[1].Kind != MarkdownCode || len(blocks[1].Lines) != 1 || blocks[1].Lines[0] != "python main.py" {
		t.Fatalf("code block: %+v", blocks[1])
	}
}

func TestParseInlineRuns_BoldAndCode(t *testing.T) {
	runs := ParseInlineRuns("**Screen Shake** uses `python`")
	if len(runs) != 3 {
		t.Fatalf("runs=%+v", runs)
	}
	if !runs[0].Bold || runs[0].Text != "Screen Shake" {
		t.Fatalf("bold: %+v", runs[0])
	}
	if !runs[2].Code || runs[2].Text != "python" {
		t.Fatalf("code: %+v", runs[2])
	}
	if InlinePlainText("**A** `b`") != "A b" {
		t.Fatal("plain text mismatch")
	}
}

func TestRenderMarkdownBlock_NoRawFences(t *testing.T) {
	rows := RenderMarkdownBlock("**Done**\n```bash\npython snake.py\n```", 80, completionTextStyle)
	body := strings.Join(rows, "\n")
	if strings.Contains(body, "```") {
		t.Fatalf("fences should be removed: %q", body)
	}
	if !strings.Contains(body, "python snake.py") {
		t.Fatalf("code content missing: %q", body)
	}
}
