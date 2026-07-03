package components

import (
	"fmt"
	"strings"
)

// BuildTurnCompletionFallback synthesizes a mandatory summary when the agent did not send one.
func BuildTurnCompletionFallback(t *Turn) string {
	if t == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("【最终状态】成功 — 任务已完成\n\n")
	b.WriteString("Changes & optimizations:\n")
	wrote := false
	for _, fc := range t.FileChanges() {
		if fc.Path == "" {
			continue
		}
		wrote = true
		line := "- " + fc.Path
		switch {
		case fc.Added > 0 && fc.Removed > 0:
			line += fmt.Sprintf(" (+%d -%d)", fc.Added, fc.Removed)
		case fc.Added > 0:
			line += fmt.Sprintf(" (+%d)", fc.Added)
		case fc.Removed > 0:
			line += fmt.Sprintf(" (-%d)", fc.Removed)
		}
		b.WriteString(line + "\n")
	}
	if !wrote {
		for _, tk := range t.Tasks {
			desc := strings.TrimSpace(tk.Description)
			if desc == "" || strings.HasPrefix(strings.ToLower(desc), "verify:") {
				continue
			}
			b.WriteString("- " + desc + "\n")
			wrote = true
		}
	}
	if !wrote {
		b.WriteString("- 任务已执行完成，详见上方工具记录。\n")
	}
	b.WriteString("\nNext steps:\n")
	b.WriteString("- 运行项目相关测试或手动验证功能\n")
	b.WriteString("- 根据验收结果继续优化或补充文档\n")
	return strings.TrimSpace(b.String())
}

// BuildTurnCompletionFailedFallback synthesizes a failure summary when the agent did not send one.
func BuildTurnCompletionFailedFallback(t *Turn) string {
	if t == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("【最终状态】失败 — 任务未完成\n\n")
	b.WriteString("Failure reason:\n")
	if msg := strings.TrimSpace(t.ErrorMsg); msg != "" {
		b.WriteString(msg + "\n")
	} else {
		b.WriteString("任务未成功完成。请查看上方失败原因与验收报告。\n")
	}
	if len(t.FileChanges()) > 0 {
		b.WriteString("\nPartial progress:\n")
		for _, fc := range t.FileChanges() {
			if fc.Path == "" {
				continue
			}
			b.WriteString("- " + fc.Path + "\n")
		}
	}
	b.WriteString("\nRecommended solution:\n")
	b.WriteString("- 查看上方工具输出，修复阻塞问题后发送 continue 或补充说明\n")
	return strings.TrimSpace(b.String())
}
