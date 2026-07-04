package agent

import (
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/session"
)

func TestIsInformationalQuestion_Weather(t *testing.T) {
	if !isInformationalQuestion("珠海今天的天气如何？") {
		t.Fatal("weather question should be informational")
	}
	if isInformationalQuestion("fix the bug in main.go") {
		t.Fatal("code task should not be informational")
	}
}

func TestClassifyByRules_WeatherQuestion(t *testing.T) {
	r := classifyByRules("珠海今天的天气如何？")
	if r.Intent != IntentChat {
		t.Fatalf("weather question intent=%q want chat (conf=%.2f %s)", r.Intent, r.Confidence, r.Reason)
	}
	if r.Confidence < confidenceHigh {
		t.Fatalf("weather question confidence=%.2f want >= %.2f", r.Confidence, confidenceHigh)
	}
}

func TestClassifyIntent_WeatherAfterCalculatorSession(t *testing.T) {
	a := New(nil, nil, nil, session.New())
	a.session.AddWithState("user", "完成一个简单的计算器", "Thinking", 0)
	a.SetOutputDir("deliverables/calculator")
	a.session.AddWithState("tool", "wrote main.go", "Working", 0)

	got := a.classifyIntent(t.Context(), "珠海今天的天气如何？", nil)
	if got != IntentChat {
		t.Fatalf("intent=%q want chat after unrelated weather question", got)
	}
}

func TestClassifyWithContext_DoesNotOverrideChat(t *testing.T) {
	a := New(nil, nil, nil, session.New())
	a.SetOutputDir("deliverables/calc")
	rule := classifyByRules("珠海今天的天气如何？")
	got := a.classifyWithContext("珠海今天的天气如何？", rule)
	if got.Intent != IntentChat {
		t.Fatalf("context override intent=%q want chat", got.Intent)
	}
}

func TestIsTopicShift_UnrelatedQuestion(t *testing.T) {
	if !isTopicShift("完成一个简单的计算器", "珠海今天的天气如何？") {
		t.Fatal("weather vs calculator should be topic shift")
	}
	if isTopicShift("implement snake game", "continue") {
		t.Fatal("continue should not be topic shift")
	}
}

func TestClassifyFollowUpIntent_InformationalAbandonsCheckpoint(t *testing.T) {
	if got := ClassifyFollowUpIntent("珠海今天的天气如何？"); got != FollowUpReplanFull {
		t.Fatalf("informational follow-up=%v want replan_full", got)
	}
}

func TestIsMetaOrCapabilityQuestion_ProductionAgent(t *testing.T) {
	msg := "要实现一个 生产级别agnet，你具备吗？"
	if !isMetaOrCapabilityQuestion(msg) {
		t.Fatal("capability question should be detected")
	}
	if !isHypotheticalConsultation(msg) {
		t.Fatal("hypothetical consultation should be detected")
	}
	if isImperativeCodeRequest(msg) {
		t.Fatal("capability question must not be imperative code request")
	}
}

func TestClassifyIntent_CapabilityQuestionAfterCalculator(t *testing.T) {
	a := New(nil, nil, nil, session.New())
	a.session.AddWithState("user", "完成一个简单的计算器", "Thinking", 0)
	a.SetOutputDir("deliverables/calculator")
	a.session.AddWithState("tool", "wrote main.go", "Working", 0)

	got := a.classifyIntent(t.Context(), "要实现一个 生产级别agnet，你具备吗？", nil)
	if got != IntentChat {
		t.Fatalf("intent=%q want chat for capability question", got)
	}
}

func TestClassifyByRules_ImperativeCodeStillWorks(t *testing.T) {
	r := classifyByRules("请帮我实现一个计算器")
	if r.Intent != IntentCodeMod {
		t.Fatalf("imperative task intent=%q want code_mod", r.Intent)
	}
}

func TestParseIntentClass(t *testing.T) {
	if parseIntentClass("chat", "") != IntentChat {
		t.Fatal("parse chat")
	}
	if parseIntentClass("code_modification", "") != IntentCodeMod {
		t.Fatal("parse code_modification")
	}
	if parseIntentClass("garbage", "珠海今天的天气如何？") != IntentChat {
		t.Fatal("fallback should use rules")
	}
}
