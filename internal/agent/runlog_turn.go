package agent

import (
	"fmt"
	"strings"
	"time"
)

// turnActionLog collects per-turn tool/text actions for a single run-log summary line.
type turnActionLog struct {
	actions   []string
	toolsOK   int
	toolsFail int
}

func (l *turnActionLog) addTool(name, summary string, ok bool) {
	if l == nil {
		return
	}
	if ok {
		l.toolsOK++
		l.actions = append(l.actions, fmt.Sprintf("%s ok %s", name, summary))
	} else {
		l.toolsFail++
		errBit := summary
		if errBit == "" {
			errBit = "failed"
		}
		l.actions = append(l.actions, fmt.Sprintf("%s FAIL %s", name, errBit))
	}
}

func (l *turnActionLog) addNote(note string) {
	if l == nil || strings.TrimSpace(note) == "" {
		return
	}
	l.actions = append(l.actions, note)
}

func (l *turnActionLog) summary() string {
	if l == nil || len(l.actions) == 0 {
		return ""
	}
	return strings.Join(l.actions, " | ")
}

func (a *Agent) resetLoopStats() {
	a.loopTurnsCompleted = 0
	a.loopToolOK = 0
	a.loopToolFail = 0
}

// LoopStats returns counters accumulated during the latest agentLoop run.
func (a *Agent) LoopStats() (turns, toolOK, toolFail int) {
	return a.loopTurnsCompleted, a.loopToolOK, a.loopToolFail
}

func (a *Agent) recordTurnComplete(turnN int, start time.Time, log *turnActionLog) {
	if a == nil || a.sharedRunLog() == nil {
		return
	}
	a.loopTurnsCompleted++
	toolsOK, toolsFail := 0, 0
	summary := "(idle)"
	if log != nil {
		a.loopToolOK += log.toolsOK
		a.loopToolFail += log.toolsFail
		toolsOK = log.toolsOK
		toolsFail = log.toolsFail
		if s := log.summary(); s != "" {
			summary = s
		}
	}
	a.logRun("turn", "%s duration=%s tools_ok=%d tools_fail=%d %s",
		formatTurnCounter(turnN, a.maxTurns),
		time.Since(start).Round(time.Millisecond),
		toolsOK, toolsFail, summary)
}
