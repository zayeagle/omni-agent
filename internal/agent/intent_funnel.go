package agent

import (
	"strings"
	"unicode/utf8"
)

// IntentFunnel implements a 3-layer classification to minimize LLM calls:
//
//	Layer 1 (Rules): Multi-signal scoring with context-aware keyword matching.
//	  Avoids single-keyword false positives by requiring multiple signals.
//	Layer 2 (Context): Enriches with session history + project knowledge.
//	Layer 3 (LLM): Only when layers 1+2 are inconclusive.

// FunnelResult captures the classification decision and confidence.
type FunnelResult struct {
	Intent     IntentClass
	Confidence float64 // 0.0 - 1.0
	Layer      int     // 1=rules, 2=context, 3=LLM
	Reason     string
}

const (
	confidenceHigh   = 0.85
	confidenceMedium = 0.60
)

// ClassifyWithFunnel applies the 3-layer funnel to determine intent.
// Returns early at any layer that reaches high confidence, saving LLM tokens.
func (a *Agent) ClassifyWithFunnel(instruction string) FunnelResult {
	if isConversationalIntent(instruction) {
		reason := "conversational"
		if isMetaOrCapabilityQuestion(instruction) {
			reason = "capability/meta question"
		} else if isHypotheticalConsultation(instruction) {
			reason = "hypothetical consultation"
		}
		return FunnelResult{Intent: IntentChat, Confidence: confidenceHigh, Layer: 1, Reason: reason}
	}

	// Layer 1: Rule-based multi-signal scoring
	result := classifyByRules(instruction)
	if result.Confidence >= confidenceHigh {
		return result
	}

	// Layer 2: Context enrichment from session history
	contextResult := a.classifyWithContext(instruction, result)
	if contextResult.Confidence >= confidenceMedium {
		return contextResult
	}

	// Layer 3 would be LLM — caller decides whether to invoke
	return contextResult
}

// ShouldSkipLLMPlan returns true when the instruction is simple enough that
// LLM-based task decomposition is unnecessary (saves one full LLM call).
// Conservative: only skips for clearly single-purpose, short instructions.
func (a *Agent) ShouldSkipLLMPlan(instruction string) bool {
	// PlanMode 2 = force single task (explicit config)
	if a.pipelineOpts.PlanMode == 2 {
		return true
	}
	// PlanMode 0 or 1 = LLM decides; only skip for obvious single-task cases
	if a.pipelineOpts.PlanMode <= 1 {
		// When PlanMode explicitly allows LLM planning, be very conservative
		// about skipping — only skip for trivially simple requests
		lower := strings.ToLower(strings.TrimSpace(instruction))
		runeLen := utf8.RuneCountInString(lower)

		// Never skip for multi-target or multi-step signals
		if containsPluralitySignals(lower) || containsMultiStepSignals(lower) {
			return false
		}

		// Only skip for very short, single-focus instructions
		if runeLen <= 30 && isSingleTargetRequest(lower) {
			return true
		}
	}

	return false
}

// classifyByRules uses multi-signal scoring to avoid single-keyword false positives.
func classifyByRules(instruction string) FunnelResult {
	s := strings.TrimSpace(instruction)
	if s == "" {
		return FunnelResult{Intent: IntentChat, Confidence: 1.0, Layer: 1, Reason: "empty"}
	}

	// Pure greetings — high confidence
	if isPureGreeting(s) {
		return FunnelResult{Intent: IntentChat, Confidence: 1.0, Layer: 1, Reason: "greeting"}
	}

	if isMetaOrCapabilityQuestion(s) || isHypotheticalConsultation(s) {
		return FunnelResult{Intent: IntentChat, Confidence: confidenceHigh, Layer: 1, Reason: "meta/hypothetical question"}
	}

	sig := analyzeIntentSignals(s)
	codeScore, chatScore := sig.CodeActionScore, sig.ChatScore

	// Determine result
	if isImperativeCodeRequest(s) && codeScore >= 0.35 {
		return FunnelResult{Intent: IntentCodeMod, Confidence: min64(codeScore+0.2, 1.0), Layer: 1, Reason: "imperative code request"}
	}
	if codeScore >= 0.6 && !sig.QuestionForm {
		return FunnelResult{Intent: IntentCodeMod, Confidence: min64(codeScore, 1.0), Layer: 1, Reason: "multi-signal code"}
	}
	if chatScore >= 0.5 && codeScore < 0.35 {
		return FunnelResult{Intent: IntentChat, Confidence: min64(chatScore, 1.0), Layer: 1, Reason: "multi-signal chat"}
	}
	if sig.QuestionForm && !sig.Imperative {
		return FunnelResult{Intent: IntentChat, Confidence: 0.75, Layer: 1, Reason: "question form without imperative"}
	}

	// Low confidence — needs context or LLM
	if codeScore > chatScore && sig.Imperative {
		return FunnelResult{Intent: IntentCodeMod, Confidence: 0.55, Layer: 1, Reason: "weak code signal"}
	}
	if hasConflictingIntentSignals(s) {
		return FunnelResult{Intent: IntentChat, Confidence: 0.55, Layer: 1, Reason: "conflicting signals → chat default"}
	}
	return FunnelResult{Intent: IntentChat, Confidence: 0.45, Layer: 1, Reason: "ambiguous → chat default"}
}

// classifyWithContext uses session history to disambiguate.
func (a *Agent) classifyWithContext(instruction string, ruleResult FunnelResult) FunnelResult {
	result := ruleResult
	result.Layer = 2

	// Prior code sessions must not override conversational intent.
	if ruleResult.Intent == IntentChat || isConversationalIntent(instruction) || hasConflictingIntentSignals(instruction) {
		result.Intent = IntentChat
		result.Confidence = confidenceHigh
		result.Reason = ruleResult.Reason + " + protected chat"
		return result
	}

	// Context may boost confidence for ongoing code work, never flip chat → code.
	if a.hasPriorCodeActivity() {
		if result.Intent == IntentCodeMod && isImperativeCodeRequest(instruction) {
			result.Confidence = min64(result.Confidence+0.25, 1.0)
			result.Reason += " + prior code activity"
		}
	}

	// Active project boosts code confidence only when the request is imperative.
	if a.outputDir != "" && result.Intent == IntentCodeMod && isImperativeCodeRequest(instruction) {
		result.Confidence = min64(result.Confidence+0.15, 1.0)
		result.Reason += " + active project"
	}

	// Multi-user-turn sessions: follow-ups are usually about ongoing work
	userTurns := 0
	for _, e := range a.session.EntriesCopy() {
		if e.Role == "user" {
			userTurns++
		}
	}
	if userTurns > 1 && result.Intent == IntentCodeMod {
		result.Confidence = min64(result.Confidence+0.1, 1.0)
	}

	return result
}

// containsMultiStepSignals detects phrasings that suggest multiple tasks.
func containsMultiStepSignals(lower string) bool {
	multiStep := []string{
		" and then ", " then ", " after that", " step ",
		"1.", "2.", "first,", "second,",
		"同时", "然后", "接着", "最后", "第一", "第二", "多个",
		"parallel", "multiple", "several",
	}
	for _, m := range multiStep {
		if strings.Contains(lower, m) {
			return true
		}
	}
	return false
}

// isSingleTargetRequest detects requests focused on one file or function.
func isSingleTargetRequest(lower string) bool {
	singleTargets := []string{
		"this file", "this function", "this method", "this class",
		"该文件", "这个文件", "这个函数", "这个方法",
	}
	for _, t := range singleTargets {
		if strings.Contains(lower, t) {
			return true
		}
	}
	// Has exactly one file extension reference
	exts := []string{".go", ".ts", ".py", ".js", ".java", ".rs", ".html", ".css"}
	extCount := 0
	for _, ext := range exts {
		if strings.Contains(lower, ext) {
			extCount++
		}
	}
	return extCount == 1 && !containsMultiStepSignals(lower)
}

// containsPluralitySignals detects quantity words suggesting multiple targets.
func containsPluralitySignals(lower string) bool {
	plurality := []string{
		"two ", "three ", "four ", "five ",
		"both ", "all ", "each ", "every ",
		"两个", "三个", "四个", "五个", "几个", "所有",
		"helpers", "files", "modules", "functions", "components",
		"endpoints", "pages", "features", "services",
	}
	for _, p := range plurality {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

func min64(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
