package observability

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// AuditEvent is one structured audit record (JSONL).
type AuditEvent struct {
	Timestamp time.Time         `json:"timestamp"`
	Category  string            `json:"category"`
	Action    string            `json:"action"`
	SessionID string            `json:"session_id,omitempty"`
	TaskID    string            `json:"task_id,omitempty"`
	Tool      string            `json:"tool,omitempty"`
	Status    string            `json:"status,omitempty"`
	Detail    string            `json:"detail,omitempty"`
	Fields    map[string]string `json:"fields,omitempty"`
}

// AuditLogger appends structured audit events to daily JSONL files.
type AuditLogger struct {
	mu        sync.Mutex
	dir       string
	sessionID string
}

func NewAuditLogger(dir, sessionID string) (*AuditLogger, error) {
	if dir == "" {
		dir = ".ai_history/audit"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &AuditLogger{dir: dir, sessionID: sessionID}, nil
}

func (l *AuditLogger) path() string {
	day := time.Now().Format("20060102")
	return filepath.Join(l.dir, day+"-audit.jsonl")
}

func (l *AuditLogger) Log(ev AuditEvent) error {
	if l == nil {
		return nil
	}
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now()
	}
	if ev.SessionID == "" {
		ev.SessionID = l.sessionID
	}
	data, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	f, err := os.OpenFile(l.path(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(data, '\n'))
	return err
}

func (l *AuditLogger) ToolCall(taskID, tool, status, detail string) {
	_ = l.Log(AuditEvent{
		Category: "tool",
		Action:   "execute",
		TaskID:   taskID,
		Tool:     tool,
		Status:   status,
		Detail:   detail,
	})
}

func (l *AuditLogger) Pipeline(stage, status, detail string) {
	_ = l.Log(AuditEvent{
		Category: "pipeline",
		Action:   stage,
		Status:   status,
		Detail:   detail,
	})
}

func (l *AuditLogger) Task(taskID, status, detail string) {
	_ = l.Log(AuditEvent{
		Category: "task",
		Action:   "dispatch",
		TaskID:   taskID,
		Status:   status,
		Detail:   detail,
	})
}
