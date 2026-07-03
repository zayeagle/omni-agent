package tui

import (
	"fmt"
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/tui/components"
)

// ensureTurnCompletionPanel guarantees a visible completion report when a coding turn ends.
func (m *model) ensureTurnCompletionPanel(t *components.Turn) {
	if t == nil || t.IsChatMode() {
		return
	}
	if t.ShouldShowCompletionPanel() {
		if strings.TrimSpace(t.CompletionText()) == "" {
			failed := t.FinalStatus == components.TurnError
			if !failed && len(t.Tasks) > 0 && !components.AllTasksSucceeded(t.Tasks) {
				done, total := components.CountTasksDone(t.Tasks)
				t.SetCompletionReport(
					"任务未全部完成。请查看上方子任务状态与验收结果。",
					t.ProjectDirText(), t.AcceptanceDetailText(), false, done, total, true,
					fmt.Sprintf("sub-tasks %d/%d done", done, total),
				)
				return
			}
			summary := components.BuildTurnCompletionFallback(t)
			if failed {
				summary = components.BuildTurnCompletionFailedFallback(t)
			} else if len(t.Tasks) > 0 {
				t.FinalizeTasksOnComplete()
			}
			t.SetCompletionReport(summary, t.ProjectDirText(), t.AcceptanceDetailText(), !failed, 0, 0, failed, t.ErrorMsg)
		}
		return
	}
	if t.FinalStatus == components.TurnDone || t.FinalStatus == components.TurnError {
		t.SetCompletionReport(
			"会话已结束，但未收到完成报告。请查看上方日志或运行记录文件。",
			"", "", false, 0, 0, true, "missing completion signal",
		)
	}
}
