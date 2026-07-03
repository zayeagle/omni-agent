package agent

import "testing"

func TestBlockShellSourceRead(t *testing.T) {
	cases := []struct {
		cmd    string
		blocked bool
	}{
		{"sed -n '350,570p' deliverables/snake-game/index.html", true},
		{"grep -n btnStart index.html", true},
		{"go build ./...", false},
		{"go test ./...", false},
		{"npm install", false},
	}
	for _, tc := range cases {
		got := blockShellSourceRead(tc.cmd)
		if tc.blocked && got == "" {
			t.Fatalf("want block for %q", tc.cmd)
		}
		if !tc.blocked && got != "" {
			t.Fatalf("want allow for %q, got %q", tc.cmd, got)
		}
	}
}
