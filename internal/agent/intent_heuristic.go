package agent

import (
	"strings"
)

// isPureGreeting reports brief thanks/hello with no task intent.
func isPureGreeting(instruction string) bool {
	s := strings.TrimSpace(instruction)
	if s == "" {
		return false
	}
	lower := strings.ToLower(s)
	exact := []string{
		"hello", "hi", "hey", "thanks", "thank you", "thx", "ok", "okay", "bye", "goodbye",
		"你好", "嗨", "谢谢", "多谢", "好的", "好吧", "再见", "嗯", "哦",
	}
	for _, g := range exact {
		if lower == g {
			return true
		}
	}
	if len([]rune(s)) <= 16 {
		for _, g := range []string{"hi ", "hello ", "thanks ", "thank you ", "你好", "谢谢"} {
			if strings.HasPrefix(lower, g) && !strings.ContainsAny(lower, "文件代码编译buildfiximplement") {
				return true
			}
		}
	}
	return false
}

// hasPriorCodeActivity is true when this session already did tool/code work.
func (a *Agent) hasPriorCodeActivity() bool {
	if strings.TrimSpace(a.outputDir) != "" {
		return true
	}
	for _, e := range a.session.EntriesCopy() {
		if e.Role == "tool" {
			return true
		}
		if len(e.AssistantToolCalls) > 0 {
			return true
		}
	}
	userTurns := 0
	for _, e := range a.session.EntriesCopy() {
		if e.Role == "user" {
			userTurns++
		}
	}
	return userTurns > 1
}

// isInformationalQuestion reports factual Q&A (weather, definitions, etc.) with no code-work intent.
func isInformationalQuestion(instruction string) bool {
	if isMetaOrCapabilityQuestion(instruction) || isHypotheticalConsultation(instruction) {
		return true
	}
	s := strings.TrimSpace(instruction)
	if s == "" || len([]rune(s)) > 160 {
		return false
	}
	if looksLikeTaskQuestion(instruction) {
		return false
	}
	if isImperativePhrase(instruction) && hasStrongCodeActionSignals(instruction) {
		return false
	}
	lower := strings.ToLower(s)

	infoTopics := []string{
		"天气", "weather", "temperature", "forecast", "气温", "下雨", "下雪",
		"新闻", "news", "股价", "汇率", "翻译", "translate", "meaning of",
	}
	for _, t := range infoTopics {
		if strings.Contains(lower, t) {
			return true
		}
	}

	questionWords := []string{
		"如何", "什么", "哪些", "哪个", "哪里", "哪儿", "谁", "多少", "几个", "为何", "为什么",
		"是否", "能不能", "可不可以", "what is", "what are", "how does", "how do",
		"why ", "who ", "where ", "when ", "tell me", "explain",
	}
	for _, w := range questionWords {
		if strings.Contains(lower, w) {
			return true
		}
	}

	if strings.Contains(s, "?") || strings.Contains(s, "？") {
		if len([]rune(s)) <= 64 {
			return true
		}
	}
	return false
}

// isTopicShift reports when a new user message is unrelated to an in-progress checkpoint task.
func isTopicShift(original, newInstr string) bool {
	original = strings.TrimSpace(original)
	newInstr = strings.TrimSpace(newInstr)
	if original == "" || newInstr == "" {
		return false
	}
	if isObviousContinue(newInstr) {
		return false
	}
	if isInformationalQuestion(newInstr) || isConversationalIntent(newInstr) {
		return true
	}
	if isImperativeCodeRequest(newInstr) && isImperativeCodeRequest(original) {
		return false
	}
	return !instructionsShareTopic(original, newInstr)
}

// instructionsShareTopic is a cheap overlap check for follow-up vs new topic.
func instructionsShareTopic(a, b string) bool {
	tokensA := topicTokens(a)
	tokensB := topicTokens(b)
	if len(tokensA) == 0 || len(tokensB) == 0 {
		return false
	}
	for t := range tokensA {
		if tokensB[t] {
			return true
		}
	}
	return false
}

func topicTokens(s string) map[string]bool {
	s = strings.ToLower(strings.TrimSpace(s))
	out := make(map[string]bool)
	for _, w := range strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '，' || r == '。' || r == '？' || r == '?' || r == '、'
	}) {
		if len([]rune(w)) < 2 {
			continue
		}
		if w == "the" || w == "一个" || w == "简单" || w == "完成" {
			continue
		}
		out[w] = true
	}
	return out
}

// clearActiveCheckpoint removes a stale on-disk checkpoint (e.g. user switched to chat).
func (a *Agent) clearActiveCheckpoint() {
	if a.cpStore != nil {
		a.cpStore.Clear()
	}
	a.clearCheckpointSnap()
}

// looksLikeSimpleChat detects clearly conversational input (strict — avoids false chat on tasks).
func looksLikeSimpleChat(instruction string) bool {
	if isMetaOrCapabilityQuestion(instruction) || isHypotheticalConsultation(instruction) {
		return true
	}
	if isInformationalQuestion(instruction) {
		return true
	}
	s := strings.TrimSpace(instruction)
	if s == "" || len([]rune(s)) > 120 {
		return false
	}
	if isImperativeCodeRequest(instruction) {
		return false
	}
	if isPureGreeting(s) {
		return true
	}

	lower := strings.ToLower(s)
	chatOpeners := []string{
		"hello", "hi ", "hi,", "thanks", "thank you", "what is", "what are",
		"explain", "why ", "how does", "how do", "tell me about", "describe",
		"你好", "谢谢", "什么是", "解释", "为什么", "怎么样", "如何", "什么", "哪里",
	}
	for _, o := range chatOpeners {
		if strings.HasPrefix(lower, o) {
			return true
		}
	}

	// Short pure Q&A (no build/check/compile verbs) — not "完成了吗？最后编译…"
	if strings.Contains(s, "?") || strings.Contains(s, "？") {
		if len([]rune(s)) <= 48 && !looksLikeTaskQuestion(s) {
			return true
		}
	}
	return false
}

// looksLikeTaskQuestion detects questions that imply code/build/verify work.
func looksLikeTaskQuestion(instruction string) bool {
	lower := strings.ToLower(strings.TrimSpace(instruction))
	taskQ := []string{
		"check", "verify", "compile", "build", "fix", "finish", "complete", "done", "ready",
		"implement", "create", "deploy", "run test", "go build", "binary", "again",
		"检查", "编译", "构建", "完成", "好了吗", "完成了吗", "修复", "验证", "二进制",
		"打包", "再次", "重新", "游戏", "项目", "工程", "deliverables",
	}
	for _, hint := range taskQ {
		if strings.Contains(lower, hint) {
			return true
		}
	}
	return false
}

// looksLikeCodeMod detects code-change intent without an LLM call.
func looksLikeCodeMod(instruction string) bool {
	return isImperativeCodeRequest(instruction)
}

// looksSimpleTask detects obvious multi-step phrasing (diagnostics / future use).
func looksSimpleTask(instruction string) bool {
	s := strings.TrimSpace(instruction)
	if s == "" || len([]rune(s)) > 280 {
		return false
	}
	lower := strings.ToLower(s)
	multiStep := []string{
		" and then ", " then ", " after that", " step 1", "1.", "2.",
		"first,", "second,", "parallel", "multiple", "several tasks",
		"同时", "然后", "接着", "最后", "第一步", "第二步", "多个",
	}
	for _, m := range multiStep {
		if strings.Contains(lower, m) {
			return false
		}
	}
	return true
}
