package llm

import (
	"testing"
)

func TestUsageFromOpenAI_DeepSeekCacheHit(t *testing.T) {
	u := usageFromOpenAI(openAIUsage{
		PromptTokens:         1000,
		CompletionTokens:     100,
		PromptCacheHitTokens: 750,
	})
	if u.CachedPromptTokens != 750 || u.PromptTokens != 1000 {
		t.Fatalf("got %+v", u)
	}
}

func TestUsageFromOpenAI_OpenAICachedDetails(t *testing.T) {
	u := usageFromOpenAI(openAIUsage{
		PromptTokens:     500,
		CompletionTokens: 20,
		PromptTokensDetails: &struct {
			CachedTokens int `json:"cached_tokens"`
		}{CachedTokens: 400},
	})
	if u.CachedPromptTokens != 400 {
		t.Fatalf("got %+v", u)
	}
}
