package observability

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Metrics holds in-process counters exported to run logs.
type Metrics struct {
	mu      sync.Mutex
	counters map[string]int64
}

func NewMetrics() *Metrics {
	return &Metrics{counters: make(map[string]int64)}
}

func (m *Metrics) Inc(name string) {
	if m == nil || name == "" {
		return
	}
	m.mu.Lock()
	m.counters[name]++
	m.mu.Unlock()
}

func (m *Metrics) Add(name string, delta int64) {
	if m == nil || name == "" {
		return
	}
	m.mu.Lock()
	m.counters[name] += delta
	m.mu.Unlock()
}

// Snapshot returns a sorted copy of all counters.
func (m *Metrics) Snapshot() map[string]int64 {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]int64, len(m.counters))
	for k, v := range m.counters {
		out[k] = v
	}
	return out
}

// FormatSummary renders counters for run-log export.
func (m *Metrics) FormatSummary() string {
	snap := m.Snapshot()
	if len(snap) == 0 {
		return ""
	}
	keys := make([]string, 0, len(snap))
	for k := range snap {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%d", k, snap[k]))
	}
	return strings.Join(parts, " ")
}

// Observer bundles audit, trace, and metrics for the agent runtime.
type Observer struct {
	Audit   *AuditLogger
	Trace   *Tracer
	Metrics *Metrics
	enabled bool
}

func NewObserver(auditDir, sessionID string, enabled bool) (*Observer, error) {
	if !enabled {
		return &Observer{Metrics: NewMetrics(), enabled: false}, nil
	}
	audit, err := NewAuditLogger(auditDir, sessionID)
	if err != nil {
		return nil, err
	}
	metrics := NewMetrics()
	return &Observer{
		Audit:   audit,
		Trace:   NewTracer(audit, metrics),
		Metrics: metrics,
		enabled: true,
	}, nil
}

func (o *Observer) Enabled() bool { return o != nil && o.enabled }

func (o *Observer) Inc(name string) {
	if o == nil || o.Metrics == nil {
		return
	}
	o.Metrics.Inc(name)
}
