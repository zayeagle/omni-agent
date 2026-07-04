package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/zayeagle/omnidev-agent/internal/llm"
	"github.com/zayeagle/omnidev-agent/internal/session"
	"github.com/zayeagle/omnidev-agent/internal/stream"
)

// TaskContract defines programmatic success checks for a sub-task.
type TaskContract struct {
	MinWriteOps int `json:"min_write_ops,omitempty"`
	MinReadOps  int `json:"min_read_ops,omitempty"`
}

// Task represents a unit of work that may depend on other tasks.
type Task struct {
	ID          string        `json:"id"`
	Description string        `json:"description"`
	DependsOn   []string      `json:"depends_on,omitempty"`
	Contract    *TaskContract `json:"contract,omitempty"`
}

// TaskResult captures the outcome of a single sub-task execution.
type TaskResult struct {
	TaskID  string `json:"task_id"`
	Success bool   `json:"success"`
	Skipped bool   `json:"skipped,omitempty"`
	Content string `json:"content"`
	Error   string `json:"error,omitempty"`
}

// SubtaskMsg carries a single subtask status update to the TUI.
type SubtaskMsg struct {
	TaskID string
	Status string // "running", "done", "error", "skipped"
	Label  string
}

// ResolveConflictMsg asks the user what to do when a checkpoint is found.
type ResolveConflictMsg struct {
	HasInProgress bool
	LastPhase     string
}

// TaskDispatcher decomposes complex instructions into parallel sub-tasks
// and orchestrates their execution via SubAgents with checkpoint support.
type TaskDispatcher struct {
	agent              *Agent
	maxParallel        int
	subAgentTimeout    time.Duration
	subAgentMaxTurns   int
	subAgentMaxRetries int
	checkpointStore    *CheckpointStore
	skipPlanConfirm    bool
}

// DispatcherOptions configures parallel sub-agent execution.
type DispatcherOptions struct {
	MaxParallel        int
	SubAgentTimeout    time.Duration
	SubAgentMaxTurns   int
	SubAgentMaxRetries int
	SkipPlanConfirm    bool // tests/headless auto-confirm via message handler
}

// DefaultDispatcherOptions returns built-in defaults when no config is supplied.
func DefaultDispatcherOptions() DispatcherOptions {
	return DispatcherOptions{
		MaxParallel:        4,
		SubAgentTimeout:    0,
		SubAgentMaxTurns:   0,
		SubAgentMaxRetries: 1,
	}
}

// NewTaskDispatcher creates a dispatcher bound to the parent agent.
func NewTaskDispatcher(agent *Agent, opts DispatcherOptions) *TaskDispatcher {
	if opts.MaxParallel < 1 {
		opts.MaxParallel = DefaultDispatcherOptions().MaxParallel
	}
	if opts.SubAgentMaxTurns < 0 {
		opts.SubAgentMaxTurns = 0 // unlimited
	}
	return &TaskDispatcher{
		agent:              agent,
		maxParallel:        opts.MaxParallel,
		subAgentTimeout:    opts.SubAgentTimeout,
		subAgentMaxTurns:   opts.SubAgentMaxTurns,
		subAgentMaxRetries: opts.SubAgentMaxRetries,
		skipPlanConfirm:    opts.SkipPlanConfirm,
	}
}

// SetCheckpointStore attaches a checkpoint store for resume/rollback.
func (d *TaskDispatcher) SetCheckpointStore(cs *CheckpointStore) {
	d.checkpointStore = cs
}

// Dispatch decomposes the instruction and executes tasks with checkpoint support.
// Always decomposes (simple tasks yield a single-task plan).
func (d *TaskDispatcher) Dispatch(ctx context.Context, instruction string, msgCh chan<- tea.Msg) (DispatchOutcome, error) {
	// Check for existing checkpoint (resume scenario)
	cp, _ := d.checkpointLoad()
	if cp != nil && cp.Phase != CheckpointDone {
		orig := strings.TrimSpace(cp.Instruction)
		if looksLikeSimpleChat(instruction) || isConversationalIntent(instruction) ||
			(orig != "" && isTopicShift(orig, instruction)) {
			d.agent.logRun("dispatch", "checkpoint cleared: unrelated message (chat/topic shift)")
			d.checkpointClear()
			cp = nil
		}
	}
	if cp != nil {
		d.agent.repairCheckpoint(cp, instruction)
		if len(cp.Tasks) > 0 {
			d.checkpointSave(cp)
		}
	}
	if cp != nil && cp.Phase != CheckpointDone && cp.Interrupted {
		// Use LLM to accurately classify the user's follow-up intent
		mode := d.agent.consumeFollowUpMode()
		if mode == FollowUpUnknown {
			mode = FollowUpContinue
		}
		// Override heuristic with LLM classification when the user provides
		// a non-trivial follow-up message (not just "继续" / empty)
		if mode != FollowUpContinue || !isObviousContinue(instruction) {
			progress := formatCheckpointProgress(cp)
			originalInstr := cp.Instruction
			if strings.TrimSpace(originalInstr) == "" {
				originalInstr = instruction
			}
			llmMode := ClassifyFollowUpWithLLM(ctx, d.agent.provider, originalInstr, progress, instruction, d.agent.retryConfig)
			if llmMode != FollowUpUnknown {
				mode = llmMode
			}
			d.agent.logRun("dispatch", "follow-up classified: heuristic=%s llm=%s final=%s", ClassifyFollowUpIntent(instruction), llmMode, mode)
		}
		cp.Interrupted = false
		d.checkpointSave(cp)
		if len(cp.Tasks) > 0 {
			originalInstr := cp.Instruction
			if strings.TrimSpace(originalInstr) == "" {
				originalInstr = instruction
			}
			switch mode {
			case FollowUpContinue:
				msgCh <- StreamChunkMsg{
					Content: fmt.Sprintf("Resuming interrupted session — %d/%d tasks completed.",
						len(cp.Results), len(cp.Tasks)),
					Done: true,
				}
				return d.dispatchWithCheckpoint(ctx, originalInstr, cp, msgCh)
			case FollowUpReplanLight:
				merged := mergeInstructions(originalInstr, instruction)
				return d.dispatchWithReplan(ctx, merged, cp, mode, msgCh)
			case FollowUpReplanFull:
				return d.dispatchWithReplan(ctx, instruction, cp, mode, msgCh)
			}
		}
		d.checkpointClear()
		cp = nil
	}
	if cp != nil && cp.Phase != CheckpointDone {
		reply := make(chan CheckpointResponse, 1)
		msgCh <- CheckpointPromptMsg{
			Phase:                string(cp.Phase),
			Completed:            len(cp.Results),
			Total:                len(cp.Tasks),
			AcceptanceIncomplete: cp.AcceptanceIncomplete,
			Reply:                reply,
		}
		var resume bool
		select {
		case resp := <-reply:
			resume = resp.Resume
		case <-ctx.Done():
			return OutcomeNotHandled, ctx.Err()
		}
		if resume {
			if len(cp.Tasks) > 0 {
				return d.dispatchWithCheckpoint(ctx, instruction, cp, msgCh)
			}
			msgCh <- StreamChunkMsg{
				Content: "Checkpoint has no tasks — starting fresh decomposition.",
				Done:    true,
			}
		}
		d.checkpointClear()
	}

	acceptancePlan := d.agent.ensureAcceptancePlan(ctx, instruction)

	// Layer 1+2 funnel check: skip LLM planning for simple single-purpose tasks
	var tasks []Task
	if d.agent.ShouldSkipLLMPlan(instruction) {
		tasks = []Task{{ID: "1", Description: instruction}}
		d.agent.logRun("dispatch", "funnel: skipped LLM plan (simple task)")
	} else {
		var err error
		tasks, err = d.Plan(ctx, instruction)
		if err != nil {
			msgCh <- StreamChunkMsg{
				Content: fmt.Sprintf("Decomposition failed (%v), falling back to sequential execution.", err),
				Done:    true,
			}
			return OutcomeNotHandled, err
		}
	}
	tasks = refineTaskPlan(tasks, instruction, nil)
	tasks = attachTaskContracts(tasks)
	tasks = d.maybeCollapseSingleFilePlan(tasks, instruction)
	tasks = reconcileVerificationTask(tasks, instruction, d.agent.resolveVerifyDir(), d.agent.session)

	cp = &Checkpoint{
		Phase:          CheckpointDecomposed,
		Tasks:          tasks,
		Instruction:    instruction,
		AcceptancePlan: acceptancePlan,
	}
	d.checkpointSave(cp)
	d.agent.initTaskQueue(newQueueJobID(instruction), tasks)

	msgCh <- TaskPlanMsg{Tasks: tasksToPlanItems(tasks)}
	d.agent.logRun("dispatch", "fresh plan: %d tasks (impl=%d)", len(tasks), len(implementationTasks(tasks)))

	if len(tasks) > 1 {
		confirmed, err := d.waitForPlanConfirm(ctx, msgCh, len(tasks))
		if err != nil {
			return OutcomeNotHandled, err
		}
		if !confirmed {
			d.checkpointClear()
			msgCh <- StreamChunkMsg{Content: "Task plan cancelled.", Done: true}
			return OutcomeCancelled, nil
		}
	}

	implTasks := implementationTasks(tasks)
	verifyTask := findVerificationTask(tasks)

	cp.Phase = CheckpointExecuting
	d.checkpointSave(cp)

	// Serial execution path: when tasks form a linear dependency chain (or only 1 task),
	// run them in the main agent loop. This preserves context between tasks and avoids
	// the overhead of spawning sub-agents with fresh sessions.
	if isLinearTaskChain(implTasks) && verifyTask != nil {
		return d.dispatchSerial(ctx, instruction, implTasks, verifyTask, cp, msgCh)
	}

	if err := d.executeTasksWithCheckpoint(ctx, cp, msgCh); err != nil {
		return OutcomeNotHandled, err
	}
	outcome := d.mergeResults(ctx, instruction, cp, msgCh)
	if outcome == OutcomeSuccess {
		d.checkpointClear()
	}
	return outcome, nil
}

// isObviousContinue returns true for empty or trivial continue messages that don't
// need LLM classification (saves an LLM call for clear-cut cases).
func isObviousContinue(msg string) bool {
	s := strings.TrimSpace(msg)
	if s == "" {
		return true
	}
	lower := strings.ToLower(s)
	return isContinuePhrase(s, lower)
}

// mergeInstructions combines the original instruction with a supplementary follow-up.
// Used when the user adds new requirements after interrupt (FollowUpReplanLight).
func mergeInstructions(original, followUp string) string {
	original = strings.TrimSpace(original)
	followUp = strings.TrimSpace(followUp)
	if original == "" {
		return followUp
	}
	if followUp == "" || isContinuePhrase(followUp, strings.ToLower(followUp)) {
		return original
	}
	return original + "\n\n[Follow-up] " + followUp
}

// isLinearTaskChain reports whether impl tasks form a sequential chain where each
// task depends on at most the previous one. When true, sub-agents are unnecessary —
// the main agent can execute them serially with shared context.
func isLinearTaskChain(implTasks []Task) bool {
	if len(implTasks) <= 1 {
		return true
	}
	sorted := sortTasksByID(implTasks)
	for i, t := range sorted {
		if i == 0 {
			if len(t.DependsOn) > 0 {
				return false
			}
			continue
		}
		if len(t.DependsOn) == 0 {
			// No dependency = can run in parallel with others → not linear
			return false
		}
		if len(t.DependsOn) > 1 {
			return false
		}
		if t.DependsOn[0] != sorted[i-1].ID {
			return false
		}
	}
	return true
}

// dispatchSerial executes a linear chain of impl tasks in the main agent loop,
// then runs verification. Preserves conversation context across tasks.
func (d *TaskDispatcher) dispatchSerial(ctx context.Context, instruction string, implTasks []Task, verifyTask *Task, cp *Checkpoint, msgCh chan<- tea.Msg) (DispatchOutcome, error) {
	completed := cp.CompletedTaskIDs()
	d.agent.logRun("dispatch", "serial execution: %d tasks in main agent loop", len(implTasks))

	for _, task := range implTasks {
		if completed[task.ID] {
			msgCh <- SubtaskMsg{TaskID: task.ID, Status: "done", Label: task.Description}
			continue
		}

		msgCh <- SubtaskMsg{TaskID: task.ID, Status: "running", Label: task.Description}
		d.agent.SetActiveSubtaskID(task.ID)

		if err := d.agent.agentLoop(ctx, msgCh, true); err != nil {
			return OutcomeNotHandled, err
		}
		if d.agent.state == StateError {
			d.signalDispatchFailed(ctx, msgCh, instruction, nil, cp.Results, "task failed: "+task.Description)
			d.checkpointClearUnlessResumable(nil)
			return OutcomeFailed, nil
		}

		if ok, why := validateSubTaskResult(task, d.agent.session, d.agent.resolveVerifyDir(), d.agent.acceptanceStrict); !ok {
			result := TaskResult{TaskID: task.ID, Success: false, Error: why}
			cp.Results = append(cp.Results, result)
			d.checkpointSave(cp)
			d.agent.signalTaskFailed(ctx, msgCh, fmt.Sprintf("task %s: %s", task.ID, why), nil, nil)
			d.checkpointClearUnlessResumable(nil)
			return OutcomeFailed, nil
		}

		result := TaskResult{TaskID: task.ID, Success: true, Content: d.agent.session.LastAssistantContent()}
		cp.Results = append(cp.Results, result)
		d.checkpointSave(cp)
		msgCh <- SubtaskMsg{TaskID: task.ID, Status: "done", Label: task.Description}
	}

	d.agent.SetActiveSubtaskID("")

	verifyResult := d.runVerificationTask(ctx, *verifyTask, msgCh)
	projectDir := d.agent.resolveVerifyDir()
	allResults := append(cp.Results, verifyResult)

	if verifyResult.Success {
		var statuses []CriterionStatus
		accepted := true
		if d.agent.exitGateVerified && len(d.agent.lastAcceptanceStatuses) > 0 && allCriteriaMet(d.agent.lastAcceptanceStatuses) {
			statuses = append([]CriterionStatus(nil), d.agent.lastAcceptanceStatuses...)
		} else {
			statuses, accepted = d.agent.driveUntilAccepted(ctx, msgCh, instruction, true, allResults)
		}
		cp.CriteriaStatus = statuses
		d.checkpointSave(cp)
		if accepted {
			d.agent.signalTaskComplete(ctx, msgCh, true, len(implTasks), projectDir, allResults, statuses)
			d.checkpointClear()
			return OutcomeSuccess, nil
		}
		d.agent.signalTaskFailed(ctx, msgCh, "could not complete task after autonomous recovery", statuses, allResults)
		d.checkpointClearUnlessResumable(statuses)
		return OutcomeFailed, nil
	}
	d.agent.signalTaskFailed(ctx, msgCh, verifyResult.Error, nil, allResults)
	d.checkpointClearUnlessResumable(nil)
	return OutcomeFailed, nil
}

// Plan decomposes an instruction into sub-tasks using the LLM (default).
// Mode 0/1: LLM decides whether to return one task or many. Mode 2: skip LLM, single task.
func (d *TaskDispatcher) Plan(ctx context.Context, instruction string) ([]Task, error) {
	return d.planTasks(ctx, instruction, "")
}

func (d *TaskDispatcher) planAfterInterrupt(ctx context.Context, instruction string, cp *Checkpoint, mode FollowUpMode) ([]Task, error) {
	progress := formatCheckpointProgress(cp)
	var extra string
	switch mode {
	case FollowUpReplanFull:
		extra = fmt.Sprintf(`

The user interrupted and may have changed direction or asked for a new plan.
Prior progress (context only — may be obsolete):
%s

Produce a fresh task breakdown for the FULL merged request below.`, progress)
	default:
		extra = fmt.Sprintf(`

The session was interrupted. Progress so far:
%s

Plan remaining or adjusted work only. Do NOT recreate finished sub-tasks. Use new task IDs for newly added work.`, progress)
	}
	return d.planTasks(ctx, instruction, extra)
}

func (d *TaskDispatcher) planTasks(ctx context.Context, instruction, extraContext string) ([]Task, error) {
	if d.agent.pipelineOpts.PlanMode == 2 {
		return ensureVerificationTask([]Task{{ID: "1", Description: instruction}}, instruction, d.agent.resolveVerifyDir(), d.agent.session), nil
	}

	layoutHint := ""
	switch d.agent.ProjectLayout() {
	case LayoutDDD:
		layoutHint = "\n- Project uses DDD layered architecture; split tasks by layer when sensible"
	case LayoutMinimal:
		layoutHint = "\n- Project is minimal scope; prefer exactly ONE task for small programs (snake game, calculator, CLI). Only split when clearly separable."
	}

	if _, rel, ok := singleFileWorkspaceDir(d.agent.OutputDir(), d.agent.resolveVerifyDir()); ok {
		layoutHint += fmt.Sprintf("\n- Single-file workspace (%s): MUST output exactly ONE implementation task — never split reading/editing the same file across sub-tasks", rel)
	}

	// Layer 2 context enrichment: inject project knowledge to reduce LLM follow-up calls
	cwd, _ := os.Getwd()
	enricher := NewContextEnricher(cwd, d.agent.OutputDir(), d.agent.session)
	if d.agent.guard != nil {
		enricher.SetGuardInfo(d.agent.guard.AnalysisSummary())
	}
	if enriched := enricher.EnrichForPlanning(instruction); enriched != "" {
		extraContext += "\n\n" + enriched
	}

	prompt := fmt.Sprintf(`You are a task planner. Analyze the request and decide how many sub-tasks are needed.

Rules:
- YOU decide: return ONE task when the work is small/cohesive; split into multiple tasks only when clearly separable or parallelizable
- Simple requests (single bug fix, one file, small feature) → exactly ONE task; put the full user request in description
- Complex requests (multiple layers, frontend+backend, independent modules) → multiple tasks with depends_on where order matters
- Write every task description in English
- Sub-tasks SHARE in-process memory (file contents, search/list results) — do NOT split reading or exploring the same file across tasks
- Tasks that can run in parallel must NOT list each other as dependencies — independent tasks run concurrently
- Output ONLY valid JSON — an array of objects with id, description, and optional depends_on
- Keep each description concise (one sentence)
- Do NOT add a final verification task — one is appended automatically after planning
- NEVER output meta-tasks (forbidden: "continue unfinished tasks", "继续完成未完成的任务", "resume previous work"). Each description must state a concrete deliverable or code change (file, feature, bugfix)%s%s

Request: %s

Output format (one task example):
[{"id": "1", "description": "implement X end-to-end"}]

Multi-task example:
[{"id": "1", "description": "do X"}, {"id": "2", "description": "do Y", "depends_on": ["1"]}]`, layoutHint, extraContext, instruction)

	messages := []llm.Message{
		{Role: "system", Content: "You are a task planner. Output only valid JSON arrays. Prefer a single task unless splitting clearly helps. No markdown, no explanation."},
		{Role: "user", Content: prompt},
	}

	resp, err := stream.RetryChat(ctx, d.agent.provider, &llm.Request{Messages: messages}, d.agent.retryConfig)
	if err != nil {
		return nil, err
	}

	jsonStr := cleanJSON(resp.Content)
	var tasks []Task
	if err := json.Unmarshal([]byte(jsonStr), &tasks); err != nil {
		return nil, fmt.Errorf("task plan parse error: %w", err)
	}

	if len(tasks) == 0 {
		tasks = []Task{{ID: "1", Description: instruction}}
	}
	tasks = refineTaskPlan(tasks, instruction, nil)
	return reconcileVerificationTask(tasks, instruction, d.agent.resolveVerifyDir(), d.agent.session), nil
}

// dispatchWithReplan runs the planner after interrupt follow-up, preserving completed work when appropriate.
func (d *TaskDispatcher) dispatchWithReplan(ctx context.Context, instruction string, cp *Checkpoint, mode FollowUpMode, msgCh chan<- tea.Msg) (DispatchOutcome, error) {
	if len(cp.AcceptancePlan.Criteria) > 0 {
		d.agent.acceptancePlan = &cp.AcceptancePlan
	}

	msgCh <- StreamChunkMsg{Content: followUpModeLabel(mode), Done: true}

	tasks, err := d.planAfterInterrupt(ctx, instruction, cp, mode)
	if err != nil {
		msgCh <- StreamChunkMsg{
			Content: fmt.Sprintf("Re-plan failed (%v), resuming previous task list.", err),
			Done:    true,
		}
		return d.dispatchWithCheckpoint(ctx, instruction, cp, msgCh)
	}
	tasks = refineTaskPlan(tasks, instruction, cp)
	tasks = reconcileVerificationTask(tasks, instruction, d.agent.resolveVerifyDir(), d.agent.session)
	if tasksContainVagueImplementation(tasks) {
		if repaired := repairCheckpointTasks(cp, instruction); !tasksContainVagueImplementation(repaired) {
			tasks = repaired
			msgCh <- StreamChunkMsg{
				Content: "Re-plan produced non-actionable tasks; resuming previous concrete plan.",
				Done:    true,
			}
		}
	}
	tasks = attachTaskContracts(tasks)
	tasks = d.maybeCollapseSingleFilePlan(tasks, instruction)

	switch mode {
	case FollowUpReplanFull:
		cp.Results = nil
	default:
		cp.Results = filterResultsForTasks(cp.Results, tasks)
	}
	cp.Tasks = tasks
	cp.Instruction = instruction
	cp.Phase = CheckpointDecomposed
	d.checkpointSave(cp)

	msgCh <- TaskPlanMsg{Tasks: tasksToPlanItems(tasks)}
	emitCheckpointTaskStates(cp, msgCh)

	if len(tasks) > 1 {
		confirmed, err := d.waitForPlanConfirm(ctx, msgCh, len(tasks))
		if err != nil {
			return OutcomeNotHandled, err
		}
		if !confirmed {
			d.checkpointClear()
			msgCh <- StreamChunkMsg{Content: "Task plan cancelled.", Done: true}
			return OutcomeCancelled, nil
		}
	}

	cp.Phase = CheckpointExecuting
	d.checkpointSave(cp)

	implTasks := implementationTasks(cp.Tasks)
	verifyTask := findVerificationTask(cp.Tasks)
	if isLinearTaskChain(implTasks) && verifyTask != nil {
		return d.dispatchSerial(ctx, instruction, implTasks, verifyTask, cp, msgCh)
	}

	if err := d.executeTasksWithCheckpoint(ctx, cp, msgCh); err != nil {
		return OutcomeNotHandled, err
	}
	outcome := d.mergeResults(ctx, instruction, cp, msgCh)
	if outcome == OutcomeSuccess {
		d.checkpointClear()
	}
	return outcome, nil
}

// dispatchWithCheckpoint handles resume after a checkpoint is found.
func (d *TaskDispatcher) dispatchWithCheckpoint(ctx context.Context, instruction string, cp *Checkpoint, msgCh chan<- tea.Msg) (DispatchOutcome, error) {
	if cp == nil || len(cp.Tasks) == 0 {
		d.checkpointClear()
		msgCh <- StreamChunkMsg{Content: "Checkpoint has no tasks — starting fresh decomposition.", Done: true}
		return OutcomeNotHandled, nil
	}
	if cp.Phase == CheckpointDone {
		d.checkpointClear()
		msgCh <- StreamChunkMsg{Content: "Previous session completed. Starting fresh.", Done: true}
		return OutcomeNotHandled, nil
	}

	if len(cp.AcceptancePlan.Criteria) > 0 {
		d.agent.acceptancePlan = &cp.AcceptancePlan
	}

	d.agent.repairCheckpoint(cp, instruction)
	d.checkpointSave(cp)
	d.agent.syncTaskQueueFromCheckpoint(instruction, cp.Tasks, cp.CompletedTaskIDs())

	if cp.AcceptanceIncomplete && len(cp.CriteriaStatus) > 0 {
		gap := formatAcceptanceGaps(cp.CriteriaStatus, true, "")
		d.agent.session.AddWithState("system", "[ACCEPTANCE RESUME]\n"+exitGateNudgePrefix+"\n\n"+gap, StateVerifying.String(), 0)
	}

	msgCh <- TaskPlanMsg{Tasks: tasksToPlanItems(cp.Tasks)}
	emitCheckpointTaskStates(cp, msgCh)

	implTasks := implementationTasks(cp.Tasks)
	verifyTask := findVerificationTask(cp.Tasks)

	msgCh <- StreamChunkMsg{
		Content: fmt.Sprintf("Resuming from checkpoint — %d/%d tasks completed. Remaining: %d",
			len(cp.Results), len(cp.Tasks), len(cp.Tasks)-len(cp.Results)),
		Done: true,
	}

	// Use serial path when tasks form a linear chain (avoid sub-agents).
	if isLinearTaskChain(implTasks) && verifyTask != nil {
		return d.dispatchSerial(ctx, instruction, implTasks, verifyTask, cp, msgCh)
	}

	err := d.executeTasksWithCheckpoint(ctx, cp, msgCh)
	if err != nil {
		return OutcomeNotHandled, err
	}
	outcome := d.mergeResults(ctx, instruction, cp, msgCh)
	if outcome == OutcomeSuccess {
		d.checkpointClear()
	}
	return outcome, nil
}

// executeTasksWithCheckpoint filters already-completed tasks and runs pending ones.
func (d *TaskDispatcher) executeTasksWithCheckpoint(ctx context.Context, cp *Checkpoint, msgCh chan<- tea.Msg) error {
	if len(implementationTasks(cp.Tasks)) > 1 {
		d.beginSharedContext()
		defer d.endSharedContext()
	}
	completed := cp.CompletedTaskIDs()

	if len(completed) >= len(cp.Tasks) {
		cp.Phase = CheckpointDone
		d.checkpointSave(cp)
		return nil
	}

	cp.Phase = CheckpointExecuting
	d.checkpointSave(cp)

	newResults := d.executeTasks(ctx, cp.Tasks, completed, msgCh)
	cp.Results = append(cp.Results, newResults...)

	allDone := cp.CompletedTaskIDs()
	if len(allDone) >= len(cp.Tasks) {
		cp.Phase = CheckpointDone
	} else {
		cp.Phase = CheckpointExecuting
	}
	d.checkpointSave(cp)
	return nil
}

// executeTasks runs tasks in numeric ID order, respecting the dependency DAG.
// A failed dependency blocks dependents (they are marked skipped, not run).
func (d *TaskDispatcher) executeTasks(ctx context.Context, allTasks []Task, completedIDs map[string]bool, msgCh chan<- tea.Msg) []TaskResult {
	allTasks = sortTasksByID(allTasks)
	results := make([]TaskResult, 0, len(allTasks))
	var mu sync.Mutex
	completed := make(map[string]bool)
	failed := make(map[string]bool)
	running := make(map[string]bool)
	for id := range completedIDs {
		completed[id] = true
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, d.maxParallel)

	var launchReady func()
	launchReady = func() {
		for {
			var toRun []Task
			mu.Lock()
			progress := false
			for _, t := range allTasks {
				if completed[t.ID] || running[t.ID] {
					continue
				}
				depFailed := ""
				depsReady := true
				for _, depID := range t.DependsOn {
					if failed[depID] {
						depFailed = depID
						break
					}
					if !completed[depID] {
						depsReady = false
						break
					}
				}
				if depFailed != "" {
					completed[t.ID] = true
					reason := fmt.Sprintf("skipped: task %s failed", depFailed)
					res := TaskResult{TaskID: t.ID, Skipped: true, Error: reason}
					results = append(results, res)
					d.appendCheckpointResult(t.ID, res)
					d.agent.markTaskQueue(t.ID, TaskQueueSkipped, reason)
					d.agent.logRun("subtask", "skipped id=%s reason=%s", t.ID, reason)
					msgCh <- SubtaskMsg{TaskID: t.ID, Status: "skipped", Label: reason}
					progress = true
					continue
				}
				if !depsReady {
					continue
				}
				running[t.ID] = true
				toRun = append(toRun, t)
				progress = true
			}
			mu.Unlock()

			if len(toRun) > 1 {
				d.agent.logRun("dispatch", "parallel launch: %d sub-tasks", len(toRun))
			}
			for _, task := range toRun {
				task := task
				wg.Add(1)
				go func() {
					sem <- struct{}{}
					defer func() { <-sem }()
					defer wg.Done()

					result := d.runSubAgent(ctx, task, msgCh)

					mu.Lock()
					completed[task.ID] = true
					running[task.ID] = false
					results = append(results, result)
					if !result.Success && !result.Skipped {
						failed[task.ID] = true
					}
					d.appendCheckpointResult(task.ID, result)
					mu.Unlock()

					launchReady()
				}()
			}

			if !progress {
				return
			}
			if len(toRun) == 0 {
				continue
			}
			return
		}
	}

	launchReady()
	wg.Wait()
	return results
}

// scaleSubAgentLimits bumps turns/timeout for heavier sub-tasks.
// baseTurns <= 0 means unlimited (no cap).
func scaleSubAgentLimits(task Task, baseTurns int, baseTimeout time.Duration) (int, time.Duration) {
	if baseTurns <= 0 {
		return 0, scaleSubAgentTimeout(task, baseTimeout)
	}
	turns := baseTurns
	timeout := baseTimeout
	if len(task.DependsOn) > 0 || len(task.Description) > 120 {
		turns += 5
		if timeout > 0 {
			timeout += 60 * time.Second
		}
	}
	if len(task.Description) > 240 {
		turns += 5
		if timeout > 0 {
			timeout += 60 * time.Second
		}
	}
	return turns, scaleSubAgentTimeout(task, timeout)
}

func scaleSubAgentTimeout(task Task, timeout time.Duration) time.Duration {
	return timeout
}

func formatSubAgentTimeoutError(err error, budget time.Duration) string {
	if budget <= 0 {
		return err.Error()
	}
	if errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "context deadline exceeded") {
		return fmt.Sprintf(
			"sub-task timed out after %s — increase sub_agent_timeout in ~/.omnidev-agent/config.json (current budget %s)",
			budget.Round(time.Second), budget.Round(time.Second),
		)
	}
	return err.Error()
}

// runSubAgent creates a lightweight sub-agent that executes a single task.
func (d *TaskDispatcher) runSubAgent(ctx context.Context, task Task, msgCh chan<- tea.Msg) (result TaskResult) {
	if IsVerificationTask(task) {
		result = d.runVerificationTask(ctx, task, msgCh)
		return result
	}

	defer func() {
		switch {
		case result.Skipped:
			d.agent.markTaskQueue(task.ID, TaskQueueSkipped, result.Error)
		case result.Success:
			d.agent.markTaskQueue(task.ID, TaskQueueDone, "")
		default:
			d.agent.markTaskQueue(task.ID, TaskQueueFailed, result.Error)
		}
	}()

	msgCh <- SubtaskMsg{TaskID: task.ID, Status: "running", Label: task.Description}
	d.agent.logRun("subtask", "start id=%s desc=%q", task.ID, truncateForDigest(task.Description, 80))
	d.agent.markTaskQueue(task.ID, TaskQueueRunning, "")

	taskDesc := task.Description
	if d.agent.sharedCtx != nil {
		d.agent.sharedCtx.RecordTaskStart(task.ID, task.Description)
		defer d.agent.sharedCtx.RecordTaskEnd(task.ID)
		if brief := d.agent.sharedCtx.SubAgentTaskBrief(task.ID); brief != "" {
			taskDesc += brief
		}
	}

	maxAttempts := 1 + d.subAgentMaxRetries
	var lastResult TaskResult

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			label := fmt.Sprintf("retry %d/%d: %s", attempt, d.subAgentMaxRetries, task.Description)
			msgCh <- SubtaskMsg{TaskID: task.ID, Status: "running", Label: label}
		}

		subSess := session.New()
		if hint := ParentContextForSubAgent(d.agent.session.Entries); hint != "" {
			subSess.AddWithState("system", hint, "parent-context", 0)
		}

		subGuard := NewProjectAwarenessGuard(d.agent.toolbox, subSess, "")
		subGuard.state = GuardDone

		scaledTurns, scaledTimeout := scaleSubAgentLimits(task, d.subAgentMaxTurns, d.subAgentTimeout)
		if scaledTimeout > 0 {
			d.agent.logRun("subtask", "budget id=%s timeout=%s turns=%d", task.ID, scaledTimeout.Round(time.Second), scaledTurns)
		} else {
			d.agent.logRun("subtask", "budget id=%s timeout=unlimited turns=%d", task.ID, scaledTurns)
		}

		subAgent := &Agent{
			state:                 StateIdle,
			provider:              d.agent.provider,
			permChecker:           d.agent.permChecker,
			toolbox:               d.agent.toolbox,
			session:               subSess,
			maxTurns:              scaledTurns,
			subAgent:              true,
			guard:                 subGuard,
			ctxMgr:                d.agent.ctxMgr,
			retryConfig:           d.agent.retryConfig,
			maxConsecutiveDenials: d.agent.maxConsecutiveDenials,
			acceptanceStrict:      d.agent.acceptanceStrict,
			pipelineOpts:          d.agent.pipelineOpts,
			contextSlim:           d.agent.contextSlim,
			sharedCtx:             d.agent.sharedCtx,
			runLog:                d.agent.sharedRunLog(),
			readCache:             newSessionReadCache(),
		}
		if dir := d.agent.OutputDir(); dir != "" {
			subAgent.SetOutputDir(dir)
		}
		subAgent.SetProjectLayout(d.agent.ProjectLayout())
		subAgent.SetActiveSubtaskID(task.ID)

		runCtx := ctx
		var cancel context.CancelFunc
		if scaledTimeout > 0 {
			runCtx, cancel = context.WithTimeout(ctx, scaledTimeout)
		}

		err := subAgent.RunLoop(runCtx, taskDesc, msgCh)
		if cancel != nil {
			cancel()
		}

		turns, toolOK, toolFail := subAgent.LoopStats()
		limitHit := subAgent.iterationLimitHit

		result = TaskResult{TaskID: task.ID}
		if err != nil {
			result.Success = false
			result.Error = formatSubAgentTimeoutError(err, scaledTimeout)
			lastResult = result
			d.agent.logRun("subtask", "fail id=%s attempt=%d turns=%d tools_ok=%d tools_fail=%d limit_hit=%v err=%s",
				task.ID, attempt+1, turns, toolOK, toolFail, limitHit, truncateForDigest(result.Error, 160))
			if attempt+1 < maxAttempts {
				msgCh <- SubtaskMsg{TaskID: task.ID, Status: "error", Label: fmt.Sprintf("attempt %d failed: %s", attempt+1, err.Error())}
				continue
			}
			msgCh <- SubtaskMsg{TaskID: task.ID, Status: "error", Label: err.Error()}
			return result
		}

		if subAgent.state == StateError {
			result.Success = false
			result.Error = "sub-agent stopped before satisfying acceptance gate"
			msgCh <- SubtaskMsg{TaskID: task.ID, Status: "error", Label: result.Error}
			return result
		}

		verifyDir := subAgent.resolveVerifyDir()
		if verifyDir != "" && !IsVerificationTask(task) {
			if !subAgent.runVerifyFixUntilPass(ctx, msgCh, verifyDir) {
				result.Success = false
				result.Error = "verification failed after retries"
				lastResult = result
				if attempt+1 < maxAttempts {
					msgCh <- SubtaskMsg{TaskID: task.ID, Status: "error", Label: result.Error}
					continue
				}
				msgCh <- SubtaskMsg{TaskID: task.ID, Status: "error", Label: result.Error}
				return result
			}
		}

		result.Content = subAgent.session.LastAssistantContent()
		if d.agent.sharedCtx != nil {
			d.agent.sharedCtx.RecordTaskComplete(task.ID, result.Content, subAgent.session)
		}
		if ok, why := validateSubTaskResult(task, subAgent.session, subAgent.resolveVerifyDir(), d.agent.acceptanceStrict); !ok {
			result.Success = false
			result.Error = why
			lastResult = result
			if attempt+1 < maxAttempts {
				msgCh <- SubtaskMsg{TaskID: task.ID, Status: "error", Label: why}
				continue
			}
			msgCh <- SubtaskMsg{TaskID: task.ID, Status: "error", Label: why}
			return result
		}

		result.Success = true
		d.agent.logRun("subtask", "done id=%s attempt=%d turns=%d tools_ok=%d tools_fail=%d limit_hit=%v",
			task.ID, attempt+1, turns, toolOK, toolFail, limitHit)
		msgCh <- SubtaskMsg{TaskID: task.ID, Status: "done", Label: task.Description}
		return result
	}

	result = lastResult
	return result
}

func (d *TaskDispatcher) mergeResults(ctx context.Context, instruction string, cp *Checkpoint, msgCh chan<- tea.Msg) DispatchOutcome {
	results := cp.Results
	d.logSubTaskResults(results)
	var sb strings.Builder
	sb.WriteString("[SUB-TASK RESULTS]\n")
	if len(results) == 0 {
		sb.WriteString("- (no parallel sub-tasks recorded)\n")
	}
	for _, r := range results {
		status := "OK"
		if !r.Success {
			status = "FAILED"
		}
		sb.WriteString(fmt.Sprintf("- [%s] %s: %s\n", status, r.TaskID, r.Content))
		if r.Error != "" {
			sb.WriteString(fmt.Sprintf("  error: %s\n", r.Error))
		}
	}
	d.agent.session.AddWithState("system", sb.String(), StateDone.String(), 0)

	projectDir := d.agent.resolveVerifyDir()
	tasksOK := auditSubTaskResults(results, len(cp.Tasks))
	statuses, accepted := d.agent.driveUntilAccepted(ctx, msgCh, instruction, true, results)
	cp.CriteriaStatus = statuses
	d.checkpointSave(cp)

	d.agent.logRun("merge", "tasks=%d results=%d tasksOK=%v accepted=%v criteria=%d/%d",
		len(cp.Tasks), len(results), tasksOK, accepted, countCriteriaMet(statuses), len(statuses))

	if tasksOK && accepted && allCriteriaMet(statuses) {
		d.agent.logRun("complete", "signal via mergeResults tasks=%d projectDir=%s", len(results), projectDir)
		d.agent.signalTaskComplete(ctx, msgCh, true, len(results), projectDir, results, statuses)
		return OutcomeSuccess
	}

	reason := "could not complete task after autonomous recovery"
	if !tasksOK {
		reason = EnrichFailureReason("one or more sub-tasks failed", results)
	} else if !accepted || !allCriteriaMet(statuses) {
		reason = "acceptance criteria not fully met"
	}
	d.agent.signalTaskFailed(ctx, msgCh, reason, statuses, results)
	return OutcomeFailed
}

func (d *TaskDispatcher) logSubTaskResults(results []TaskResult) {
	if len(results) == 0 {
		d.agent.logRun("dispatcher", "sub-task audit: no results recorded")
		return
	}
	for _, r := range results {
		if r.Success {
			d.agent.logRun("dispatcher", "sub-task %s OK", r.TaskID)
		} else {
			errMsg := r.Error
			if errMsg == "" {
				errMsg = "unknown"
			}
			d.agent.logRun("dispatcher", "sub-task %s FAILED err=%s", r.TaskID, errMsg)
		}
	}
}

func (d *TaskDispatcher) signalDispatchFailed(ctx context.Context, msgCh chan<- tea.Msg, instruction string, statuses []CriterionStatus, results []TaskResult, reason string) {
	d.agent.signalTaskFailed(ctx, msgCh, reason, statuses, results)
}

func tasksToPlanItems(tasks []Task) []TaskPlanItem {
	items := make([]TaskPlanItem, len(tasks))
	for i, t := range tasks {
		items[i] = TaskPlanItem{
			ID:          t.ID,
			Description: t.Description,
			DependsOn:   append([]string(nil), t.DependsOn...),
		}
	}
	return items
}

// Rollback rolls back a specific task and re-executes from there.
func (d *TaskDispatcher) Rollback(ctx context.Context, taskID string, msgCh chan<- tea.Msg) (bool, error) {
	cp, _ := d.checkpointLoad()
	if cp == nil {
		msgCh <- StreamChunkMsg{Content: "No checkpoint to rollback.", Done: true}
		return false, nil
	}
	cp.RollbackTo(taskID)
	d.checkpointSave(cp)

	msgCh <- StreamChunkMsg{
		Content: fmt.Sprintf("Rolled back task %s and its dependents. Resuming execution...", taskID),
		Done:    true,
	}
	err := d.executeTasksWithCheckpoint(ctx, cp, msgCh)
	if err != nil {
		return false, err
	}
	outcome := d.mergeResults(ctx, cp.Instruction, cp, msgCh)
	if outcome == OutcomeSuccess {
		d.checkpointClear()
	}
	return outcome == OutcomeSuccess, nil
}

// showTaskPlan sends the task plan to the TUI.
func (d *TaskDispatcher) showTaskPlan(tasks []Task, msgCh chan<- tea.Msg) {
	type kv struct{ id string; depth int }
	var items []kv
	var calcDepth func(t Task, visited map[string]bool, depthSoFar int)
	var depthMap = make(map[string]int)
	calcDepth = func(t Task, visited map[string]bool, depthSoFar int) {
		if _, ok := depthMap[t.ID]; ok {
			if depthSoFar > depthMap[t.ID] {
				depthMap[t.ID] = depthSoFar
			}
			return
		}
		if visited[t.ID] {
			return
		}
		visited[t.ID] = true
		depthMap[t.ID] = depthSoFar
		for _, depID := range t.DependsOn {
			for _, dt := range tasks {
				if dt.ID == depID {
					calcDepth(dt, visited, depthSoFar+1)
					break
				}
			}
		}
	}
	for _, t := range tasks {
		calcDepth(t, make(map[string]bool), 0)
	}
	for _, t := range tasks {
		items = append(items, kv{t.ID, depthMap[t.ID]})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].depth != items[j].depth {
			return items[i].depth < items[j].depth
		}
		return items[i].id < items[j].id
	})

	taskLookup := make(map[string]Task, len(tasks))
	for _, t := range tasks {
		taskLookup[t.ID] = t
	}

	var sb strings.Builder
	sb.WriteString("Task Plan:\n")
	for _, it := range items {
		t := taskLookup[it.id]
		sb.WriteString(fmt.Sprintf("  [%s] %s", t.ID, t.Description))
		if len(t.DependsOn) > 0 {
			sb.WriteString(fmt.Sprintf("  (depends: %s)", strings.Join(t.DependsOn, ", ")))
		}
		sb.WriteString("\n")
	}
	msgCh <- StreamChunkMsg{Content: sb.String(), Done: true}
}

// appendCheckpointResult adds a single task result to the on-disk checkpoint.
func (d *TaskDispatcher) appendCheckpointResult(taskID string, result TaskResult) {
	if d.checkpointStore == nil {
		return
	}
	cp, err := d.checkpointStore.Load()
	if err != nil || cp == nil {
		return
	}
	cp.Results = append(cp.Results, result)
	d.checkpointStore.Save(cp)
}

func (d *TaskDispatcher) checkpointSave(cp *Checkpoint) {
	if d.checkpointStore != nil {
		preservePlanTasks(cp)
		if err := d.checkpointStore.Save(cp); err != nil && d.agent != nil {
			d.agent.logRun("checkpoint", "save failed: %v", err)
		}
	}
	if d.agent != nil {
		d.agent.rememberCheckpoint(cp)
	}
}

func (d *TaskDispatcher) checkpointLoad() (*Checkpoint, error) {
	if d.checkpointStore == nil {
		return nil, nil
	}
	return d.checkpointStore.Load()
}

func (d *TaskDispatcher) checkpointClearUnlessResumable(criteria []CriterionStatus) {
	if d.agent.acceptanceStrict && len(criteria) > 0 && !allCriteriaMet(criteria) {
		return
	}
	d.checkpointClear()
}

func (d *TaskDispatcher) checkpointClear() {
	if d.checkpointStore != nil {
		d.checkpointStore.Clear()
	}
	if d.agent != nil {
		d.agent.clearCheckpointSnap()
		d.agent.clearTaskQueue()
	}
}

func (d *TaskDispatcher) waitForPlanConfirm(ctx context.Context, msgCh chan<- tea.Msg, taskCount int) (bool, error) {
	if d.skipPlanConfirm || taskCount <= 1 {
		return true, nil
	}
	reply := make(chan TaskPlanConfirmResponse, 1)
	msgCh <- TaskPlanConfirmMsg{TaskCount: taskCount, Reply: reply}
	select {
	case resp := <-reply:
		return resp.Confirmed, nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
}

// cleanJSON extracts JSON from LLM responses that may contain markdown.
func cleanJSON(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}

func sortTasksByID(tasks []Task) []Task {
	out := make([]Task, len(tasks))
	copy(out, tasks)
	sort.Slice(out, func(i, j int) bool {
		ai, aErr := parseTaskNum(out[i].ID)
		bj, bErr := parseTaskNum(out[j].ID)
		if aErr == nil && bErr == nil {
			return ai < bj
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func parseTaskNum(id string) (int, error) {
	var n int
	_, err := fmt.Sscanf(strings.TrimSpace(id), "%d", &n)
	return n, err
}
