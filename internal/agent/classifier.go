package agent

import (
	"context"
	"strings"

	"github.com/zayeagle/omnidev-agent/internal/llm"
	"github.com/zayeagle/omnidev-agent/internal/stream"
)

// IntentClass categorizes a user's instruction.
type IntentClass string

const (
	// IntentChat — conversation, Q&A, capability checks; no file changes.
	IntentChat IntentClass = "chat"

	// IntentCodeMod — user wants code/files created, edited, built, or verified.
	IntentCodeMod IntentClass = "code_modification"
)

const classifierPrompt = `You classify the user's latest message for a coding agent.

Output EXACTLY one token: chat OR code_modification

## chat
- Questions, explanations, opinions, brainstorming
- Capability checks: "can you…", "你具备吗", "do you support…"
- Hypothetical consultation BEFORE committing: "如果要实现X，你可以吗"
- General knowledge: weather, definitions, comparisons
- No request to read/write project files right now

## code_modification
- Explicit commands to implement, fix, refactor, create files, run builds/tests
- Follow-ups on ongoing implementation ("continue the snake game", "fix compile error")
- Status checks tied to project work ("is the build passing?", "完成了吗，编译一下")

## Examples
"What's the weather in Zhuhai?" → chat
"要实现一个生产级 agent，你具备吗？" → chat
"Can you explain goroutines?" → chat
"请帮我实现一个计算器" → code_modification
"Fix the login bug in auth.go" → code_modification
"继续完成未完成的代码" → code_modification
"Is go test ./... passing?" → code_modification

Reply with ONLY: chat or code_modification`

// Classifier uses an LLM call to determine whether a user instruction is
// simple chat or requires code modification.
type Classifier struct {
	provider    llm.Provider
	retryConfig stream.RetryConfig
}

// NewClassifier creates a classifier using the given LLM provider.
func NewClassifier(provider llm.Provider) *Classifier {
	return &Classifier{provider: provider, retryConfig: stream.DefaultRetryConfig()}
}

func (c *Classifier) SetRetryConfig(cfg stream.RetryConfig) { c.retryConfig = cfg }

// Classify sends a fast LLM call to categorize the user intent.
func (c *Classifier) Classify(ctx context.Context, instruction string) IntentClass {
	return c.ClassifyWithHint(ctx, instruction, "")
}

// ClassifyWithHint includes optional session context for ambiguous follow-ups.
func (c *Classifier) ClassifyWithHint(ctx context.Context, instruction, sessionHint string) IntentClass {
	userContent := instruction
	if h := strings.TrimSpace(sessionHint); h != "" {
		userContent = "Session context:\n" + h + "\n\nLatest user message:\n" + instruction
	}

	messages := []llm.Message{
		{Role: "system", Content: classifierPrompt},
		{Role: "user", Content: userContent},
	}

	resp, err := stream.RetryChat(ctx, c.provider, &llm.Request{
		Messages: messages,
	}, c.retryConfig)
	if err != nil {
		return classifyIntentFallback(instruction)
	}

	return parseIntentClass(resp.Content, instruction)
}

func classifyIntentFallback(instruction string) IntentClass {
	if isConversationalIntent(instruction) || hasConflictingIntentSignals(instruction) {
		return IntentChat
	}
	if isImperativeCodeRequest(instruction) {
		return IntentCodeMod
	}
	return IntentChat
}

func parseIntentClass(response, instruction string) IntentClass {
	s := strings.TrimSpace(strings.ToLower(response))
	if i := strings.IndexAny(s, "\n\r\t "); i >= 0 {
		s = s[:i]
	}
	s = strings.Trim(s, " .\"'`")
	switch s {
	case "chat", "conversation", "qa", "q&a":
		return IntentChat
	case "code_modification", "code", "code_mod", "codemod", "task", "implement":
		return IntentCodeMod
	}
	if strings.Contains(s, "code") && !strings.Contains(s, "chat") {
		return IntentCodeMod
	}
	if strings.Contains(s, "chat") {
		return IntentChat
	}
	return classifyIntentFallback(instruction)
}
