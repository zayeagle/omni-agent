package agent

import (
	"context"
	"strings"
	"time"

	"github.com/zayeagle/omnidev-agent/internal/llm"
	"github.com/zayeagle/omnidev-agent/internal/stream"
)

// FollowUpMode decides how to handle a message after Ctrl+C interrupt.
type FollowUpMode int

const (
	FollowUpUnknown FollowUpMode = iota
	FollowUpContinue
	FollowUpReplanLight
	FollowUpReplanFull
)

func (m FollowUpMode) String() string {
	switch m {
	case FollowUpContinue:
		return "continue"
	case FollowUpReplanLight:
		return "replan_light"
	case FollowUpReplanFull:
		return "replan_full"
	default:
		return "unknown"
	}
}

// ClassifyFollowUpIntent picks resume vs light/full re-plan using heuristics.
// Used as a fast fallback when no LLM provider is available.
func ClassifyFollowUpIntent(followUp string) FollowUpMode {
	s := strings.TrimSpace(followUp)
	if s == "" {
		return FollowUpContinue
	}
	if isConversationalIntent(s) || (looksLikeSimpleChat(s) && !looksLikeTaskQuestion(s)) {
		return FollowUpReplanFull
	}
	lower := strings.ToLower(s)

	if matchesAny(lower, forceReplanPhrases) {
		return FollowUpReplanFull
	}
	if isContinuePhrase(s, lower) {
		return FollowUpContinue
	}
	if matchesAny(lower, newDirectionPhrases) {
		return FollowUpReplanFull
	}
	if matchesAny(lower, supplementPhrases) || looksLikeCodeMod(s) {
		return FollowUpReplanLight
	}
	if len([]rune(s)) <= 16 {
		return FollowUpContinue
	}
	return FollowUpReplanLight
}

// ClassifyFollowUpWithLLM uses the LLM to analyze the relationship between the
// original task, current progress, and the user's new message. Returns a more
// accurate FollowUpMode than heuristic-only classification.
func ClassifyFollowUpWithLLM(ctx context.Context, provider llm.Provider, originalInstruction, progress, newMessage string, retryConf stream.RetryConfig) FollowUpMode {
	if provider == nil {
		return ClassifyFollowUpIntent(newMessage)
	}

	// Fast-path: clear heuristic cases don't need an LLM call
	heuristic := ClassifyFollowUpIntent(newMessage)
	s := strings.TrimSpace(newMessage)
	lower := strings.ToLower(s)
	if s == "" || isContinuePhrase(s, lower) || matchesAny(lower, forceReplanPhrases) {
		return heuristic
	}

	classifyCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	prompt := buildFollowUpClassifyPrompt(originalInstruction, progress, newMessage)
	msgs := []llm.Message{
		{Role: "system", Content: "You are a task classifier. Output ONLY one word: CONTINUE, ADD, or REPLAN. No explanation."},
		{Role: "user", Content: prompt},
	}

	resp, err := stream.RetryChat(classifyCtx, provider, &llm.Request{Messages: msgs}, retryConf)
	if err != nil {
		return heuristic
	}

	return parseFollowUpClassification(resp.Content, heuristic)
}

func buildFollowUpClassifyPrompt(originalInstruction, progress, newMessage string) string {
	var b strings.Builder
	b.WriteString("Original task:\n")
	b.WriteString(originalInstruction)
	b.WriteString("\n\nProgress so far:\n")
	if progress == "" {
		b.WriteString("(no completed sub-tasks)")
	} else {
		b.WriteString(progress)
	}
	b.WriteString("\n\nUser's new message after interruption:\n")
	b.WriteString(newMessage)
	b.WriteString("\n\nClassify the user's intent:\n")
	b.WriteString("- CONTINUE: user wants to resume the original task (just continue where we left off)\n")
	b.WriteString("- ADD: user wants to add new requirements to the existing task (keep completed work, add new sub-tasks)\n")
	b.WriteString("- REPLAN: user wants to change direction entirely (abandon current plan, start fresh)\n")
	b.WriteString("\nOutput exactly ONE word: CONTINUE, ADD, or REPLAN")
	return b.String()
}

func parseFollowUpClassification(response string, fallback FollowUpMode) FollowUpMode {
	s := strings.TrimSpace(strings.ToUpper(response))
	// Handle multi-line or padded responses
	lines := strings.Split(s, "\n")
	if len(lines) > 0 {
		s = strings.TrimSpace(lines[0])
	}
	switch {
	case strings.Contains(s, "CONTINUE"):
		return FollowUpContinue
	case strings.Contains(s, "ADD"):
		return FollowUpReplanLight
	case strings.Contains(s, "REPLAN"):
		return FollowUpReplanFull
	default:
		return fallback
	}
}

func isContinuePhrase(s, lower string) bool {
	if len([]rune(s)) > 24 {
		return false
	}
	exact := []string{
		"continue", "resume", "go on", "keep going", "proceed", "carry on",
		"继续", "接着", "接着做", "继续做", "继续吧", "往下做", "go ahead",
	}
	for _, p := range exact {
		if lower == p || strings.HasPrefix(lower, p+" ") || strings.HasPrefix(lower, p+",") {
			return true
		}
	}
	return false
}

func matchesAny(lower string, phrases []string) bool {
	for _, p := range phrases {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

var forceReplanPhrases = []string{
	"重新规划", "重规划", "重新分解", "重做计划", "重新计划",
	"replan", "re-plan", "re plan", "new plan", "redesign tasks", "redecompose",
}

var newDirectionPhrases = []string{
	"instead of", "rather than", "switch to", "stop doing", "forget about",
	"don't do", "do not do", "abandon", "change direction", "pivot to",
	"改成", "改为", "别做", "不要做了", "换成", "不做", "放弃", "改做", "转向",
}

var supplementPhrases = []string{
	"also ", "additionally", "add ", "and add", "plus ", "as well",
	"另外", "还要", "补充", "再加", "顺便", "同时", "以及", "并且",
}

func followUpModeLabel(mode FollowUpMode) string {
	switch mode {
	case FollowUpContinue:
		return "Resuming previous task plan."
	case FollowUpReplanLight:
		return "Re-planning tasks (adjusting plan, preserving completed work)."
	case FollowUpReplanFull:
		return "Re-planning tasks (fresh decomposition)."
	default:
		return "Resuming previous task plan."
	}
}

func formatCheckpointProgress(cp *Checkpoint) string {
	if cp == nil || len(cp.Tasks) == 0 {
		return "(no prior sub-tasks)"
	}
	completed := cp.CompletedTaskIDs()
	var b strings.Builder
	for _, t := range cp.Tasks {
		status := "pending"
		if completed[t.ID] {
			status = "completed"
			for _, r := range cp.Results {
				if r.TaskID == t.ID && !r.Success {
					status = "failed"
					break
				}
			}
		}
		b.WriteString("- [")
		b.WriteString(t.ID)
		b.WriteString("] ")
		b.WriteString(t.Description)
		b.WriteString(": ")
		b.WriteString(status)
		b.WriteRune('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}

func filterResultsForTasks(results []TaskResult, tasks []Task) []TaskResult {
	if len(results) == 0 || len(tasks) == 0 {
		return nil
	}
	ids := make(map[string]bool, len(tasks))
	for _, t := range tasks {
		ids[t.ID] = true
	}
	out := make([]TaskResult, 0, len(results))
	for _, r := range results {
		if ids[r.TaskID] && r.Success {
			out = append(out, r)
		}
	}
	return out
}
