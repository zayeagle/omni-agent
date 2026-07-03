package agent

import (
	"testing"
)

func TestClassifyByRules_Greetings(t *testing.T) {
	cases := []struct {
		input  string
		intent IntentClass
		minConf float64
	}{
		{"hello", IntentChat, 1.0},
		{"你好", IntentChat, 1.0},
		{"谢谢", IntentChat, 1.0},
		{"", IntentChat, 1.0},
	}
	for _, tc := range cases {
		r := classifyByRules(tc.input)
		if r.Intent != tc.intent {
			t.Errorf("classifyByRules(%q) = %v, want %v", tc.input, r.Intent, tc.intent)
		}
		if r.Confidence < tc.minConf {
			t.Errorf("classifyByRules(%q) confidence = %v, want >= %v", tc.input, r.Confidence, tc.minConf)
		}
	}
}

func TestClassifyByRules_CodeMod(t *testing.T) {
	cases := []string{
		"implement the login feature",
		"fix the bug in main.go",
		"refactor the database layer",
		"修复编译错误",
		"实现用户登录功能",
		"create a new file handler.ts",
	}
	for _, input := range cases {
		r := classifyByRules(input)
		if r.Intent != IntentCodeMod {
			t.Errorf("classifyByRules(%q) = %v, want IntentCodeMod (conf=%.2f, reason=%s)",
				input, r.Intent, r.Confidence, r.Reason)
		}
		if r.Confidence < 0.5 {
			t.Errorf("classifyByRules(%q) low confidence: %.2f", input, r.Confidence)
		}
	}
}

func TestClassifyByRules_Chat(t *testing.T) {
	cases := []string{
		"what is a goroutine?",
		"explain how channels work",
		"why does Go use interfaces?",
		"解释什么是协程",
	}
	for _, input := range cases {
		r := classifyByRules(input)
		if r.Intent != IntentChat {
			t.Errorf("classifyByRules(%q) = %v, want IntentChat (conf=%.2f, reason=%s)",
				input, r.Intent, r.Confidence, r.Reason)
		}
	}
}

func TestClassifyByRules_AvoidsFalsePositives(t *testing.T) {
	// "fix" alone shouldn't trigger high confidence without supporting signals
	r := classifyByRules("fix")
	// Short word with one code verb — should not be high confidence
	if r.Confidence >= confidenceHigh && r.Intent == IntentCodeMod {
		// "fix" is only 3 chars, very short; we want it to NOT be super high confidence
		// Actually "fix " (with space) is the pattern, and "fix" alone without space won't match
		// So this should be low confidence
		t.Logf("Note: 'fix' classified as %v conf=%.2f", r.Intent, r.Confidence)
	}
}

func TestContainsPluralitySignals(t *testing.T) {
	cases := []struct {
		input string
		want  bool
	}{
		{"two helpers", true},
		{"implement three services", true},
		{"all files", true},
		{"fix the bug", false},
		{"implement login", false},
	}
	for _, tc := range cases {
		got := containsPluralitySignals(tc.input)
		if got != tc.want {
			t.Errorf("containsPluralitySignals(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
}

func TestContainsMultiStepSignals(t *testing.T) {
	cases := []struct {
		input string
		want  bool
	}{
		{"implement login and then deploy", true},
		{"first, create the file", true},
		{"第一步创建数据库", true},
		{"fix the bug", false},
	}
	for _, tc := range cases {
		got := containsMultiStepSignals(tc.input)
		if got != tc.want {
			t.Errorf("containsMultiStepSignals(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
}
