package observability

import (
	"fmt"
	"sync"
	"time"
)

// Span tracks one pipeline or operation segment.
type Span struct {
	Name      string
	Start     time.Time
	End       time.Time
	Err       error
	Fields    map[string]string
	parent    *Tracer
}

func (s *Span) EndSpan(err error) {
	if s == nil || s.parent == nil {
		return
	}
	s.End = time.Now()
	s.Err = err
	s.parent.finish(s)
}

// Tracer records active spans and emits audit/metrics on completion.
type Tracer struct {
	mu       sync.Mutex
	audit    *AuditLogger
	metrics  *Metrics
	active   map[string]int
}

func NewTracer(audit *AuditLogger, metrics *Metrics) *Tracer {
	return &Tracer{
		audit:   audit,
		metrics: metrics,
		active:  make(map[string]int),
	}
}

func (t *Tracer) Start(name string) *Span {
	if t == nil {
		return &Span{Name: name}
	}
	t.mu.Lock()
	t.active[name]++
	t.mu.Unlock()
	if t.metrics != nil {
		t.metrics.Inc("span_start_" + sanitizeMetric(name))
	}
	return &Span{Name: name, Start: time.Now(), parent: t}
}

func (t *Tracer) finish(s *Span) {
	if t == nil {
		return
	}
	status := "ok"
	detail := fmt.Sprintf("duration=%s", s.End.Sub(s.Start).Round(time.Millisecond))
	if s.Err != nil {
		status = "error"
		detail = fmt.Sprintf("%s err=%v", detail, s.Err)
	}
	if t.audit != nil {
		t.audit.Pipeline(s.Name, status, detail)
	}
	if t.metrics != nil {
		t.metrics.Inc("span_end_" + sanitizeMetric(s.Name))
		if s.Err != nil {
			t.metrics.Inc("span_error_" + sanitizeMetric(s.Name))
		}
	}
	t.mu.Lock()
	if t.active[s.Name] > 0 {
		t.active[s.Name]--
	}
	t.mu.Unlock()
}

func sanitizeMetric(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			out = append(out, c)
		} else {
			out = append(out, '_')
		}
	}
	return string(out)
}
