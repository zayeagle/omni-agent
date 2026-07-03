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

// intentSignal represents a single classification signal with weight.
type intentSignal struct {
	name   string
	weight float64
}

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
	lower := strings.ToLower(s)
	runeLen := utf8.RuneCountInString(s)

	// Pure greetings — high confidence
	if isPureGreeting(s) {
		return FunnelResult{Intent: IntentChat, Confidence: 1.0, Layer: 1, Reason: "greeting"}
	}

	var codeScore, chatScore float64

	// Signal group: action verbs (strong code indicators)
	actionVerbs := []struct {
		pattern string
		weight  float64
	}{
		{"implement", 0.4}, {"create ", 0.3}, {"fix ", 0.4}, {"refactor", 0.4},
		{"debug", 0.35}, {"build", 0.3}, {"write ", 0.3}, {"add ", 0.25},
		{"update ", 0.25}, {"modify", 0.3}, {"delete ", 0.3}, {"remove ", 0.25},
		{"deploy", 0.3}, {"compile", 0.35}, {"install", 0.25},
		{"实现", 0.4}, {"修改", 0.3}, {"创建", 0.3}, {"删除", 0.3},
		{"修复", 0.4}, {"重构", 0.4}, {"编译", 0.35}, {"构建", 0.3},
		{"完成", 0.25}, {"优化", 0.3}, {"配置", 0.25},
	}
	for _, av := range actionVerbs {
		if strings.Contains(lower, av.pattern) {
			codeScore += av.weight
		}
	}

	// Signal group: file/code references
	codeRefs := []struct {
		pattern string
		weight  float64
	}{
		{".go", 0.3}, {".ts", 0.3}, {".py", 0.3}, {".js", 0.3},
		{".java", 0.3}, {".rs", 0.3}, {".md", 0.15},
		{"function", 0.2}, {"class ", 0.2}, {"module", 0.2},
		{"package", 0.2}, {"interface", 0.2}, {"struct", 0.2},
		{"文件", 0.2}, {"函数", 0.2}, {"代码", 0.2}, {"接口", 0.2},
	}
	for _, cr := range codeRefs {
		if strings.Contains(lower, cr.pattern) {
			codeScore += cr.weight
		}
	}

	// Signal group: chat indicators
	chatIndicators := []struct {
		pattern string
		weight  float64
	}{
		{"what is", 0.35}, {"what are", 0.35}, {"explain", 0.4},
		{"why ", 0.3}, {"how does", 0.35}, {"tell me", 0.35},
		{"describe", 0.35}, {"什么是", 0.35}, {"为什么", 0.3},
		{"解释", 0.4}, {"怎么样", 0.25}, {"区别", 0.3},
	}
	for _, ci := range chatIndicators {
		if strings.Contains(lower, ci.pattern) {
			chatScore += ci.weight
		}
	}

	// Length signal: very short inputs lean toward chat
	if runeLen <= 8 {
		chatScore += 0.2
	}

	// Question mark without code verbs leans chat
	if (strings.Contains(s, "?") || strings.Contains(s, "？")) && codeScore < 0.3 {
		chatScore += 0.25
	}

	// Determine result
	if codeScore >= 0.6 {
		return FunnelResult{Intent: IntentCodeMod, Confidence: min64(codeScore, 1.0), Layer: 1, Reason: "multi-signal code"}
	}
	if chatScore >= 0.5 && codeScore < 0.3 {
		return FunnelResult{Intent: IntentChat, Confidence: min64(chatScore, 1.0), Layer: 1, Reason: "multi-signal chat"}
	}

	// Low confidence — needs context or LLM
	if codeScore > chatScore {
		return FunnelResult{Intent: IntentCodeMod, Confidence: 0.5, Layer: 1, Reason: "weak code signal"}
	}
	return FunnelResult{Intent: IntentChat, Confidence: 0.4, Layer: 1, Reason: "ambiguous"}
}

// classifyWithContext uses session history to disambiguate.
func (a *Agent) classifyWithContext(instruction string, ruleResult FunnelResult) FunnelResult {
	result := ruleResult
	result.Layer = 2

	// If session already has code activity, bias toward code
	if a.hasPriorCodeActivity() {
		if result.Intent == IntentCodeMod {
			result.Confidence = min64(result.Confidence+0.25, 1.0)
			result.Reason += " + prior code activity"
		} else if result.Confidence < 0.7 {
			// Ambiguous but has code context → likely follow-up code request
			result.Intent = IntentCodeMod
			result.Confidence = 0.7
			result.Reason = "context: prior code activity biases toward code"
		}
	}

	// If output dir is set, user is in a project → code work
	if a.outputDir != "" && result.Intent != IntentChat {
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
