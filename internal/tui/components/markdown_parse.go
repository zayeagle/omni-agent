package components

import "strings"

// MarkdownBlockKind classifies a parsed markdown fragment for terminal rendering.
type MarkdownBlockKind int

const (
	MarkdownParagraph MarkdownBlockKind = iota
	MarkdownCode
)

// MarkdownBlock is a paragraph or fenced code block with markdown syntax removed.
type MarkdownBlock struct {
	Kind  MarkdownBlockKind
	Lines []string
}

// StyledRun is a fragment of one line with inline emphasis.
type StyledRun struct {
	Text string
	Bold bool
	Code bool
}

// ParseMarkdownBlocks splits text into plain paragraphs and code blocks.
func ParseMarkdownBlocks(text string) []MarkdownBlock {
	var blocks []MarkdownBlock
	var para []string
	inCode := false
	var code []string

	flushPara := func() {
		if len(para) == 0 {
			return
		}
		blocks = append(blocks, MarkdownBlock{Kind: MarkdownParagraph, Lines: append([]string(nil), para...)})
		para = nil
	}

	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			if inCode {
				blocks = append(blocks, MarkdownBlock{Kind: MarkdownCode, Lines: append([]string(nil), code...)})
				code = nil
				inCode = false
			} else {
				flushPara()
				inCode = true
			}
			continue
		}
		if inCode {
			code = append(code, line)
			continue
		}
		para = append(para, line)
	}
	if inCode && len(code) > 0 {
		blocks = append(blocks, MarkdownBlock{Kind: MarkdownCode, Lines: code})
	}
	flushPara()
	return blocks
}

// ParseInlineRuns extracts **bold** and `code` spans from one line.
func ParseInlineRuns(s string) []StyledRun {
	if s == "" {
		return nil
	}
	var runs []StyledRun
	i := 0
	for i < len(s) {
		if strings.HasPrefix(s[i:], "**") {
			j := strings.Index(s[i+2:], "**")
			if j >= 0 {
				runs = append(runs, StyledRun{Text: s[i+2 : i+2+j], Bold: true})
				i += 4 + j
				continue
			}
		}
		if s[i] == '`' {
			j := strings.IndexByte(s[i+1:], '`')
			if j >= 0 {
				runs = append(runs, StyledRun{Text: s[i+1 : i+1+j], Code: true})
				i += 2 + j
				continue
			}
		}
		start := i
		for i < len(s) {
			if strings.HasPrefix(s[i:], "**") || s[i] == '`' {
				break
			}
			i++
		}
		if i == start {
			runs = append(runs, StyledRun{Text: string(s[i])})
			i++
			continue
		}
		runs = append(runs, StyledRun{Text: s[start:i]})
	}
	return runs
}

// InlinePlainText returns visible text without markdown markers.
func InlinePlainText(s string) string {
	var b strings.Builder
	for _, r := range ParseInlineRuns(s) {
		b.WriteString(r.Text)
	}
	return b.String()
}
