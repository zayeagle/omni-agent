package agent

import (
	"strings"
	"unicode/utf8"
)

// IntentSignals captures rule-layer features used by the classification funnel.
type IntentSignals struct {
	QuestionForm    bool
	CapabilityAsk   bool
	Hypothetical    bool
	Imperative      bool
	CodeActionScore float64
	ChatScore       float64
}

// analyzeIntentSignals scores an instruction without session context.
func analyzeIntentSignals(instruction string) IntentSignals {
	s := strings.TrimSpace(instruction)
	lower := strings.ToLower(s)
	sig := IntentSignals{
		QuestionForm:  isQuestionForm(s),
		CapabilityAsk: isMetaOrCapabilityQuestion(s),
		Hypothetical:  isHypotheticalConsultation(s),
		Imperative:    isImperativePhrase(s),
	}
	sig.CodeActionScore, sig.ChatScore = scoreIntentLexicon(lower, s)
	return sig
}

// isConversationalIntent reports chat/Q&A — no file changes should start yet.
func isConversationalIntent(instruction string) bool {
	s := strings.TrimSpace(instruction)
	if s == "" || isPureGreeting(s) {
		return true
	}
	if isMetaOrCapabilityQuestion(s) || isHypotheticalConsultation(s) {
		return true
	}
	if isInformationalQuestion(s) {
		return true
	}
	return looksLikeSimpleChat(instruction)
}

// isMetaOrCapabilityQuestion detects questions about the agent's abilities (not actionable tasks).
func isMetaOrCapabilityQuestion(instruction string) bool {
	s := strings.TrimSpace(instruction)
	if s == "" {
		return false
	}
	lower := strings.ToLower(s)

	direct := []string{
		"你具备", "你有能力", "你能吗", "你可以吗", "你是否能", "你是否可以", "你会不会",
		"能否", "可不可以", "是否可以", "是否具备", "有没有能力", "支持吗", "可以吗",
		"are you able", "are you capable", "can you", "could you", "do you support",
		"do you have the capability", "do you have ability", "would you be able",
	}
	for _, p := range direct {
		if strings.Contains(lower, p) {
			return isQuestionForm(s) || strings.Contains(s, "你") || strings.Contains(lower, "you")
		}
	}

	if isQuestionForm(s) && (strings.Contains(s, "你") || strings.Contains(lower, " you ")) {
		aboutAgent := []string{
			"具备", "能力", "capable", "ability", "support", "handle", "擅长", "会", "能",
		}
		for _, w := range aboutAgent {
			if strings.Contains(lower, w) {
				return true
			}
		}
	}
	return false
}

// isHypotheticalConsultation detects "what if / 如果要…" style consultation before committing to work.
func isHypotheticalConsultation(instruction string) bool {
	s := strings.TrimSpace(instruction)
	if s == "" || !isQuestionForm(s) {
		return false
	}
	lower := strings.ToLower(s)
	prefixes := []string{
		"如果要", "假如", "要是", "倘若", "假设", "如果说", "万一",
		"what if", "if i want", "if you were", "if we were", "suppose ",
		"hypothetically",
	}
	for _, p := range prefixes {
		if strings.Contains(lower, p) {
			return true
		}
	}
	// "要实现 X，你…吗" — goal stated but asking agent, not commanding
	if strings.Contains(s, "要实现") || strings.Contains(s, "想要实现") || strings.Contains(s, "想做") {
		if strings.Contains(s, "你") && isQuestionForm(s) {
			return true
		}
	}
	return false
}

// isQuestionForm reports interrogative phrasing.
func isQuestionForm(instruction string) bool {
	s := strings.TrimSpace(instruction)
	if s == "" {
		return false
	}
	if strings.HasSuffix(s, "？") || strings.HasSuffix(s, "?") {
		return true
	}
	if strings.Contains(s, "吗") {
		return true
	}
	lower := strings.ToLower(s)
	for _, p := range []string{"what ", "why ", "how ", "who ", "where ", "when ", "which "} {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}
	return false
}

// isImperativePhrase detects explicit commands to perform work.
func isImperativePhrase(instruction string) bool {
	s := strings.TrimSpace(instruction)
	lower := strings.ToLower(s)
	imperatives := []string{
		"请帮我", "帮我", "请", "麻烦", "需要你做", "请你", "现在开始", "直接",
		"please ", "help me ", "go ahead", "i need you to", "start by",
	}
	for _, p := range imperatives {
		if strings.Contains(lower, p) {
			return true
		}
	}
	if !isQuestionForm(s) && !isMetaOrCapabilityQuestion(s) && !isHypotheticalConsultation(s) {
		for _, p := range []string{"implement ", "fix ", "create ", "build ", "refactor ", "实现", "修复", "创建", "构建"} {
			if strings.Contains(lower, p) {
				return true
			}
		}
	}
	return false
}

// isImperativeCodeRequest is true when the user clearly wants code/file work started.
func isImperativeCodeRequest(instruction string) bool {
	if isMetaOrCapabilityQuestion(instruction) || isHypotheticalConsultation(instruction) {
		return false
	}
	if looksLikeTaskQuestion(instruction) {
		return true
	}
	if !isImperativePhrase(instruction) && isQuestionForm(instruction) {
		return false
	}
	return hasStrongCodeActionSignals(instruction)
}

// hasConflictingIntentSignals is true when lexicon suggests both chat and code (rules alone are unreliable).
func hasConflictingIntentSignals(instruction string) bool {
	if looksLikeTaskQuestion(instruction) || isImperativeCodeRequest(instruction) {
		return false
	}
	sig := analyzeIntentSignals(instruction)
	if sig.CapabilityAsk || sig.Hypothetical {
		return sig.CodeActionScore >= 0.3
	}
	if sig.QuestionForm && sig.CodeActionScore >= 0.35 && !sig.Imperative {
		return true
	}
	return sig.CodeActionScore >= 0.4 && sig.ChatScore >= 0.35
}

func hasStrongCodeActionSignals(instruction string) bool {
	return analyzeIntentSignals(instruction).CodeActionScore >= 0.35
}

func scoreIntentLexicon(lower, original string) (codeScore, chatScore float64) {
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

	chatIndicators := []struct {
		pattern string
		weight  float64
	}{
		{"what is", 0.35}, {"what are", 0.35}, {"explain", 0.4},
		{"why ", 0.3}, {"how does", 0.35}, {"tell me", 0.35},
		{"describe", 0.35}, {"什么是", 0.35}, {"为什么", 0.3},
		{"解释", 0.4}, {"怎么样", 0.25}, {"区别", 0.3},
		{"如何", 0.4}, {"什么", 0.35}, {"哪里", 0.35}, {"多少", 0.3},
		{"天气", 0.5}, {"weather", 0.5},
		{"具备", 0.45}, {"能力", 0.35}, {"can you", 0.4}, {"are you", 0.35},
	}
	for _, ci := range chatIndicators {
		if strings.Contains(lower, ci.pattern) {
			chatScore += ci.weight
		}
	}

	if utf8.RuneCountInString(original) <= 8 {
		chatScore += 0.2
	}
	if isQuestionForm(original) && codeScore < 0.5 {
		chatScore += 0.25
	}
	if isMetaOrCapabilityQuestion(original) {
		chatScore += 0.5
		codeScore *= 0.5
	}
	if isHypotheticalConsultation(original) {
		chatScore += 0.4
		codeScore *= 0.5
	}
	return codeScore, chatScore
}
