package runlog

import (
	"fmt"
	"os"
	"sync"
	"time"
)

var (
	processMu  sync.Mutex
	processLog *Logger
)

// OpenProcess opens exactly one run-log file for the current OS process.
// A second call returns the same logger (same file) until CloseProcess runs.
func OpenProcess() (*Logger, error) {
	processMu.Lock()
	defer processMu.Unlock()
	if processLog != nil {
		return processLog, nil
	}
	l, err := createProcessLog()
	if err != nil {
		return nil, err
	}
	processLog = l
	return processLog, nil
}

// Current returns the process run logger, or nil if OpenProcess has not succeeded.
func Current() *Logger {
	processMu.Lock()
	defer processMu.Unlock()
	return processLog
}

// CloseProcess writes a shutdown line and closes the process run log.
func CloseProcess() error {
	processMu.Lock()
	l := processLog
	processLog = nil
	processMu.Unlock()
	if l == nil {
		return nil
	}
	l.Line("shutdown", "process run log closed path=%s", l.Path())
	return l.Close()
}

func createProcessLog() (*Logger, error) {
	dir, err := resolveLogDir()
	if err != nil {
		dir = "."
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fallback, fbErr := executableDir()
		if fbErr != nil {
			return nil, fmt.Errorf("log dir %q: %w", dir, err)
		}
		dir = fallback
	}
	name := fmt.Sprintf("omnidev-agent-%s.log", time.Now().Format("20060102-150405"))
	path := os.Getenv("OMNIDEV_RUN_LOG_FILE")
	if path == "" {
		path = fmt.Sprintf("%s/%s", dir, name)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open log %q: %w", path, err)
	}
	l := &Logger{path: path, f: f}
	l.Line("init", "process started pid=%d path=%s", os.Getpid(), path)
	return l, nil
}
