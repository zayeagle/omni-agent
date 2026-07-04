package agent

import (
	"fmt"
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/llm"
	"github.com/zayeagle/omnidev-agent/internal/session"
)

const sessionContextHeader = "[SESSION CONTEXT — live state for this turn; conversation history above is authoritative]\n"

// buildMessages assembles cache-stable LLM messages:
//   - [0] static system (byte-stable across turns in a session)
//   - [1..n] immutable conversation history (frozen tool payloads, slim assistant args)
//   - [n+1] optional dynamic session context tail (explored files, sub-agent state)
func (a *Agent) buildMessages() []llm.Message {
	entries := a.session.EntriesCopy()
	minKeep := a.contextSlim.MinKeepEntries
	if minKeep <= 0 {
		minKeep = defaultContextMinKeep
	}
	if a.ctxMgr != nil && len(entries) > minKeep && a.ctxMgr.ShouldSummarize(entries) {
		a.recordMemoryPreCompaction(entries, minKeep)
		compacted, err := a.ctxMgr.Compact(entries, minKeep)
		if err == nil && len(compacted) > 0 && len(compacted) < len(entries) {
			entries = compacted
			a.session.ReplaceEntries(compacted)
		}
	}

	a.freezeToolHistoryForLLM(entries)

	msgs := []llm.Message{
		llm.NewMessage("system", a.buildStaticSystem()),
	}
	msgs = append(msgs, a.historyMessages(entries)...)

	if tail := a.buildSessionContextTail(entries); tail != "" {
		msgs = append(msgs, llm.NewMessage("system", sessionContextHeader+tail))
	}
	return msgs
}

// buildStaticSystem returns the stable prefix cached by the provider across turns.
func (a *Agent) buildStaticSystem() string {
	sys := "You are a helpful coding assistant. You have access to tools. Use them when needed. Always respond in English."
	sys += explorationGuidance(a.outputDir)
	sys += "\n\nTool calls: Put ALL required parameters inside the tool_call JSON (not only in prose). " +
		"write_file requires {\"path\":\"relative/file\",\"content\":\"...\"}; " +
		"edit_file requires path, old_snippet, new_snippet. " +
		"To change HTML/JS/CSS/Go source: read_file once (omit limit for the full file), then edit_file with an exact old_snippet. " +
		"Do NOT use shell_exec sed/grep/cat/head/tail to read source files — use read_file + edit_file only."
	sys += "\n\nVerification: When checking your work, use `go build ./...` first. " +
		"Run `go test ./...` only when the user asked for tests or when fixing existing test failures. " +
		"Never run long-lived processes (`go run`, dev servers, background servers) — they block the agent and are rejected. " +
		"If build or tests fail, analyze errors, fix code, and install dependencies with shell_exec (go mod tidy, npm install, etc.; may require approval). " +
		"A final verify step runs automatically until build (and tests when requested) pass."
	if a.outputDir != "" {
		sys += fmt.Sprintf("\n\nIMPORTANT: All generated code MUST be written under the directory: %s\nUse paths relative to that directory (e.g. main.go). NEVER create new project files in the repository root, internal/, cmd/, or tests/.", displayOutputDir(a.outputDir))
		if a.projectLayout != "" {
			sys += "\n\n" + compactLayoutGuidance(a.projectLayout)
		}
	}
	if a.skillCatalog != nil && a.skillCatalog.Count() > 0 {
		sys += fmt.Sprintf("\n\nSkills: %d SKILL.md loaded — call list_skills then load_skill before specialized workflows.", a.skillCatalog.Count())
	}
	if a.mcpManager != nil && a.mcpManager.ToolCount() > 0 {
		sys += fmt.Sprintf("\n\nMCP: %d external tool(s) connected (names prefixed mcp_).", a.mcpManager.ToolCount())
	}
	if addendum := reviewSystemAddendum(latestUserInstruction(a.session)); addendum != "" {
		sys += addendum
	}
	return sys
}

// buildSessionContextTail holds per-turn dynamic hints at the END of the message list
// so provider prefix-cache can reuse the static system + full history.
func (a *Agent) buildSessionContextTail(entries []session.Entry) string {
	var parts []string
	if a.subAgent && a.sharedCtx != nil {
		if s := strings.TrimSpace(a.sharedCtx.SubAgentSystemAddendum(a.activeSubtaskID)); s != "" {
			parts = append(parts, s)
		}
	} else if s := strings.TrimSpace(exploredFilesAddendum(entries)); s != "" {
		parts = append(parts, s)
	}
	if query := lastUserContent(entries); query != "" {
		if mem := a.recallMemoryBlock(query); mem != "" {
			parts = append(parts, mem)
		}
	}
	return strings.Join(parts, "\n\n")
}

func lastUserContent(entries []session.Entry) string {
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].Role == "user" {
			return strings.TrimSpace(entries[i].Content)
		}
	}
	return ""
}

func (a *Agent) historyMessages(entries []session.Entry) []llm.Message {
	var msgs []llm.Message
	var pending []session.ToolCallData

	flushPending := func() {
		for _, tc := range pending {
			id := toolCallID(tc.ID, tc.Name)
			msgs = append(msgs, llm.NewToolMessage(id, "[tool cancelled: no result recorded]"))
		}
		pending = nil
	}

	for _, e := range entries {
		switch e.Role {
		case "tool":
			if len(pending) == 0 {
				content := e.Content
				if content == "" && len(e.ToolCalls) > 0 {
					content = e.ToolCalls[0].Result
				}
				msgs = append(msgs, llm.NewMessage("system", "[tool result] "+content))
				continue
			}
			if len(e.ToolCalls) > 0 {
				for _, tc := range e.ToolCalls {
					id := toolCallID(tc.ID, tc.Name)
					msgs = append(msgs, llm.NewToolMessage(id, toolPayloadForLLM(tc)))
					pending = removePendingToolCall(pending, id)
				}
			} else {
				id := toolCallID(pending[0].ID, pending[0].Name)
				msgs = append(msgs, llm.NewToolMessage(id, e.Content))
				pending = pending[1:]
			}
		case "assistant":
			if len(e.AssistantToolCalls) > 0 {
				flushPending()
				msg := llm.Message{Role: "assistant"}
				if e.Content != "" {
					msg.Content = e.Content
				}
				for _, tc := range e.AssistantToolCalls {
					msg.ToolCalls = append(msg.ToolCalls, llm.ToolCall{
						ID:        tc.ID,
						Name:      tc.Name,
						Arguments: SlimToolArguments(tc.Name, tc.Arguments),
					})
				}
				msgs = append(msgs, msg)
				pending = append([]session.ToolCallData(nil), e.AssistantToolCalls...)
			} else {
				flushPending()
				msgs = append(msgs, llm.NewMessage(e.Role, e.Content))
			}
		default:
			flushPending()
			content := e.Content
			if e.Role == "system" && strings.Contains(content, "[PROJECT ANALYSIS]") {
				content = CompressGuardAnalysis(content, a.contextSlim.GuardAnalysisMax)
			}
			msgs = append(msgs, llm.NewMessage(e.Role, content))
		}
	}
	flushPending()
	return msgs
}

func toolCallID(id, name string) string {
	if strings.TrimSpace(id) != "" {
		return id
	}
	return name
}

func removePendingToolCall(pending []session.ToolCallData, id string) []session.ToolCallData {
	for i, tc := range pending {
		if toolCallID(tc.ID, tc.Name) == id {
			return append(pending[:i], pending[i+1:]...)
		}
	}
	if len(pending) > 0 {
		return pending[1:]
	}
	return pending
}

func toolPayloadForLLM(tc session.ToolCallEntry) string {
	if tc.LLMResult != "" {
		return tc.LLMResult
	}
	if tc.Error != "" {
		return tc.Error
	}
	return tc.Result
}

// freezeToolHistoryForLLM archives old tool results once (never rewritten on later turns).
func (a *Agent) freezeToolHistoryForLLM(entries []session.Entry) {
	keepFull := a.contextSlim.ToolResultsKeepFull
	if keepFull <= 0 {
		keepFull = defaultToolResultsKeepFull
	}
	recency := toolEntryRecency(entries)
	pinned := latestReadFileResultIDs(entries)

	a.session.MutateToolCalls(func(entryIdx int, tc *session.ToolCallEntry) {
		if tc.LLMResult != "" {
			return
		}
		r, ok := recency[entryIdx]
		if !ok || r < keepFull {
			return
		}
		tcID := tc.ID
		if tcID == "" {
			tcID = tc.Name
		}
		if tc.Name == "read_file" {
			if _, pin := pinned[tcID]; pin {
				return
			}
		}
		body := tc.Result
		if tc.Error != "" {
			body = tc.Error
		}
		tc.LLMResult = SlimToolResultForHistory(tc.Name, body)
	})
}

func formatLLMUsage(u llm.Usage) string {
	if u.PromptTokens == 0 && u.CompletionTokens == 0 {
		return ""
	}
	pct := 0.0
	if u.PromptTokens > 0 && u.CachedPromptTokens > 0 {
		pct = float64(u.CachedPromptTokens) / float64(u.PromptTokens) * 100
	}
	if u.CachedPromptTokens > 0 {
		return fmt.Sprintf("prompt=%d cached=%d (%.1f%%) completion=%d",
			u.PromptTokens, u.CachedPromptTokens, pct, u.CompletionTokens)
	}
	return fmt.Sprintf("prompt=%d completion=%d", u.PromptTokens, u.CompletionTokens)
}
