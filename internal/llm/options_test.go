package llm

import "testing"

func TestResolved_KeepsZeroTimeout(t *testing.T) {
	o := Options{TimeoutSec: 0, GatewayMode: GatewayOpenAI}.Resolved()
	if o.TimeoutSec != 0 {
		t.Fatalf("expected timeout 0 (unlimited), got %d", o.TimeoutSec)
	}
}

func TestHTTPClientTimeout_Unlimited(t *testing.T) {
	if d := HTTPClientTimeout(0); d != 0 {
		t.Fatalf("expected 0 duration for unlimited, got %v", d)
	}
}

func TestHTTPClientTimeout_Positive(t *testing.T) {
	if d := HTTPClientTimeout(90); d != 90*1e9 {
		t.Fatalf("expected 90s, got %v", d)
	}
}
