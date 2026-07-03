package tui

import (
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

const tviewPinnedTailMinConvRows = 1

func (m *model) tviewPinnedTailBudget(scrollH int) int {
	budget := scrollH - tviewPinnedTailMinConvRows
	if budget < 1 {
		return scrollH
	}
	return budget
}

func (m *model) tviewPinsTail(ex scrollExtras, scrollH int) bool {
	return ActiveBackend() == BackendTView && m.tviewPinnedTailRows(ex) > 0
}

// fitTViewPinnedTailDisplay renders the pinned tail and fits it to the scroll budget.
// When the tail exceeds the budget, structural sections (Files changed, Project location)
// and the task panel header are preserved; only the scrollable middle (e.g. long Summary) is trimmed.
func (m *model) fitTViewPinnedTailDisplay(ex scrollExtras, scrollH, width int) []string {
	rendered := m.renderTViewPinnedTailLines(m.tviewPinnedTail(ex), width)
	if len(ex.tviewCompletionPin) == 0 {
		return rendered
	}
	budget := m.tviewPinnedTailBudget(scrollH)
	if len(rendered) <= budget {
		return rendered
	}
	return capTViewFlatTailPreserveSections(rendered, budget)
}

func (m *model) tviewPinnedTailDisplayRows(ex scrollExtras, scrollH int) int {
	return len(m.fitTViewPinnedTailDisplay(ex, scrollH, m.layoutWidth()))
}

func capTViewFlatTailPreserveSections(flat []string, maxRows int) []string {
	if maxRows <= 0 || len(flat) <= maxRows {
		return flat
	}
	reserveStart := tviewTailReserveStart(flat)
	if reserveStart < 0 {
		return flat[len(flat)-maxRows:]
	}
	reserved := flat[reserveStart:]
	head := flat[:reserveStart]
	headBudget := maxRows - len(reserved)
	if headBudget <= 0 {
		return trimFlatTailStructural(reserved, maxRows)
	}
	if len(head) > headBudget {
		head = preserveTViewTaskHeader(head, headBudget)
	}
	out := append(head, reserved...)
	if len(out) > maxRows {
		return trimFlatTailStructural(out, maxRows)
	}
	return out
}

func trimFlatTailStructural(flat []string, maxRows int) []string {
	if len(flat) <= maxRows {
		return flat
	}
	start := tviewTailReserveStart(flat)
	if start < 0 {
		return flat[len(flat)-maxRows:]
	}
	tail := flat[start:]
	if len(tail) > maxRows {
		return capStructuralTailOnly(tail, maxRows)
	}
	headBudget := maxRows - len(tail)
	head := flat[:start]
	if len(head) > headBudget {
		head = preserveTViewTaskHeader(head, headBudget)
	}
	return append(head, tail...)
}

func capStructuralTailOnly(tail []string, maxRows int) []string {
	if len(tail) <= maxRows {
		return tail
	}
	filesIdx, projectIdx := -1, -1
	for i, line := range tail {
		plain := strings.TrimSpace(stripTViewTags(line))
		if strings.Contains(plain, "Files changed") {
			filesIdx = i
		}
		if strings.Contains(plain, components.CompletionProjectLocationLabel()) {
			projectIdx = i
		}
	}
	if projectIdx >= 0 {
		projectBlock := tail[projectIdx:]
		if filesIdx >= 0 && filesIdx < projectIdx {
			minFiles := minTViewFilesBlock(tail[filesIdx:projectIdx])
			combined := append(minFiles, projectBlock...)
			if len(combined) <= maxRows {
				return combined
			}
			if len(projectBlock) >= maxRows {
				return projectBlock[len(projectBlock)-maxRows:]
			}
			budget := maxRows - len(projectBlock)
			if budget >= len(minFiles) {
				return append(minFiles[:budget], projectBlock...)
			}
			return append(minFiles[:budget], projectBlock...)
		}
		if len(projectBlock) >= maxRows {
			return projectBlock[len(projectBlock)-maxRows:]
		}
		return append(tail[len(tail)-(maxRows-len(projectBlock)):projectIdx], projectBlock...)
	}
	return tail[len(tail)-maxRows:]
}

func minTViewFilesBlock(filesBlock []string) []string {
	if len(filesBlock) == 0 {
		return nil
	}
	out := []string{filesBlock[0]}
	for _, line := range filesBlock[1:] {
		plain := strings.TrimSpace(stripTViewTags(line))
		if plain == "" || strings.Contains(plain, components.CompletionSectionDivider) {
			continue
		}
		out = append(out, line)
		break
	}
	return out
}

func tviewTailReserveStart(flat []string) int {
	reserveStart := len(flat)
	for i, line := range flat {
		plain := strings.TrimSpace(stripTViewTags(line))
		if plain == "Files changed" || plain == components.CompletionProjectLocationLabel() ||
			strings.Contains(plain, "Files changed") || strings.Contains(plain, components.CompletionProjectLocationLabel()) {
			if i < reserveStart {
				reserveStart = i
			}
		}
	}
	if reserveStart < len(flat) {
		return reserveStart
	}
	return -1
}

func preserveTViewTaskHeader(head []string, budget int) []string {
	if budget <= 0 || len(head) <= budget {
		return head
	}
	todoIdx := -1
	for i, line := range head {
		if strings.Contains(stripTViewTags(line), "To-dos") {
			todoIdx = i
			break
		}
	}
	if todoIdx >= 0 && len(head)-todoIdx <= budget {
		return head[todoIdx:]
	}
	return head[len(head)-budget:]
}
