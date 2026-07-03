package llm

import (
	"context"
	"net/http"
	"time"
)

// httpClientForContext builds an HTTP client for one LLM request.
// When ctx carries a deadline (sub-agent budget), the client timeout follows the
// remaining budget so a short config timeout (e.g. 120s) does not abort a longer sub-task run.
func httpClientForContext(ctx context.Context, configuredSec int) *http.Client {
	configured := HTTPClientTimeout(configuredSec)
	timeout := configured
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			remaining = time.Millisecond
		}
		if configured <= 0 || remaining > configured {
			timeout = remaining
		}
	}
	return &http.Client{Timeout: timeout}
}
