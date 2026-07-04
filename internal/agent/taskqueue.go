package agent

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// TaskQueueStatus marks durable task execution state.
type TaskQueueStatus string

const (
	TaskQueuePending  TaskQueueStatus = "pending"
	TaskQueueRunning  TaskQueueStatus = "running"
	TaskQueueDone     TaskQueueStatus = "done"
	TaskQueueFailed   TaskQueueStatus = "failed"
	TaskQueueSkipped  TaskQueueStatus = "skipped"
)

// TaskQueueEntry is one durable queue record (append-only WAL).
type TaskQueueEntry struct {
	JobID     string          `json:"job_id"`
	TaskID    string          `json:"task_id"`
	Status    TaskQueueStatus `json:"status"`
	Updated   time.Time       `json:"updated"`
	Error     string          `json:"error,omitempty"`
	Attempt   int             `json:"attempt,omitempty"`
}

// TaskQueueStore persists task execution state for crash recovery.
type TaskQueueStore struct {
	mu       sync.Mutex
	dir      string
	walPath  string
	statePath string
	jobID    string
	entries  map[string]TaskQueueEntry // taskID -> latest
}

func NewTaskQueueStore(dir string) *TaskQueueStore {
	if dir == "" {
		dir = ".ai_history/checkpoints"
	}
	return &TaskQueueStore{
		dir:       dir,
		walPath:   filepath.Join(dir, "task_queue.jsonl"),
		statePath: filepath.Join(dir, "task_queue_state.json"),
		entries:   make(map[string]TaskQueueEntry),
	}
}

// Load reads the latest queue snapshot (falls back to WAL replay).
func (q *TaskQueueStore) Load() error {
	if q == nil {
		return nil
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if data, err := os.ReadFile(q.statePath); err == nil {
		var entries []TaskQueueEntry
		if json.Unmarshal(data, &entries) == nil {
			q.entries = make(map[string]TaskQueueEntry, len(entries))
			for _, e := range entries {
				q.entries[e.TaskID] = e
			}
			if len(q.entries) > 0 {
				q.jobID = entries[0].JobID
			}
			return nil
		}
	}
	return q.replayWALLocked()
}

func (q *TaskQueueStore) replayWALLocked() error {
	f, err := os.Open(q.walPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		var e TaskQueueEntry
		if json.Unmarshal([]byte(line), &e) != nil {
			continue
		}
		q.entries[e.TaskID] = e
		if e.JobID != "" {
			q.jobID = e.JobID
		}
	}
	return sc.Err()
}

// InitJob starts a new job with pending tasks.
func (q *TaskQueueStore) InitJob(jobID string, taskIDs []string) error {
	if q == nil {
		return nil
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.jobID = jobID
	q.entries = make(map[string]TaskQueueEntry, len(taskIDs))
	now := time.Now()
	for _, id := range taskIDs {
		e := TaskQueueEntry{
			JobID:   jobID,
			TaskID:  id,
			Status:  TaskQueuePending,
			Updated: now,
		}
		q.entries[id] = e
		if err := q.appendWALLocked(e); err != nil {
			return err
		}
	}
	return q.snapshotLocked()
}

// UpdateStatus records a task state transition.
func (q *TaskQueueStore) UpdateStatus(taskID string, status TaskQueueStatus, errMsg string) error {
	if q == nil {
		return nil
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	prev := q.entries[taskID]
	e := TaskQueueEntry{
		JobID:   q.jobID,
		TaskID:  taskID,
		Status:  status,
		Updated: time.Now(),
		Error:   errMsg,
		Attempt: prev.Attempt,
	}
	if status == TaskQueueRunning {
		e.Attempt = prev.Attempt + 1
	}
	q.entries[taskID] = e
	if err := q.appendWALLocked(e); err != nil {
		return err
	}
	return q.snapshotLocked()
}

func (q *TaskQueueStore) appendWALLocked(e TaskQueueEntry) error {
	if err := os.MkdirAll(q.dir, 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(q.walPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(data, '\n'))
	return err
}

func (q *TaskQueueStore) snapshotLocked() error {
	list := make([]TaskQueueEntry, 0, len(q.entries))
	for _, e := range q.entries {
		list = append(list, e)
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp := q.statePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, q.statePath)
}

// PendingTaskIDs returns task IDs not yet done/failed/skipped.
func (q *TaskQueueStore) PendingTaskIDs() []string {
	if q == nil {
		return nil
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	var out []string
	for id, e := range q.entries {
		switch e.Status {
		case TaskQueueDone, TaskQueueFailed, TaskQueueSkipped:
			continue
		default:
			out = append(out, id)
		}
	}
	return out
}

// Clear removes durable queue files after job completion.
func (q *TaskQueueStore) Clear() error {
	if q == nil {
		return nil
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.entries = make(map[string]TaskQueueEntry)
	q.jobID = ""
	_ = os.Remove(q.statePath)
	_ = os.Remove(q.walPath)
	return nil
}

// SyncFromCheckpoint aligns queue with checkpoint completed set.
func (q *TaskQueueStore) SyncFromCheckpoint(jobID string, tasks []Task, completed map[string]bool) error {
	if q == nil || len(tasks) == 0 {
		return nil
	}
	ids := make([]string, len(tasks))
	for i, t := range tasks {
		ids[i] = t.ID
	}
	if err := q.Load(); err != nil {
		return err
	}
	if q.jobID == "" || q.jobID != jobID {
		if err := q.InitJob(jobID, ids); err != nil {
			return err
		}
	}
	for _, t := range tasks {
		if completed[t.ID] {
			_ = q.UpdateStatus(t.ID, TaskQueueDone, "")
		}
	}
	return nil
}

func newQueueJobID(instruction string) string {
	hash := time.Now().UnixNano()
	prefix := instruction
	if len(prefix) > 24 {
		prefix = prefix[:24]
	}
	return fmt.Sprintf("job-%d-%s", hash, sanitizeJobPrefix(prefix))
}

func sanitizeJobPrefix(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			out = append(out, c)
		} else if c == ' ' || c == '-' {
			out = append(out, '_')
		}
	}
	if len(out) == 0 {
		return "run"
	}
	return string(out)
}
