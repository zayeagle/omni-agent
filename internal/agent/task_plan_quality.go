package agent

import (
	"regexp"
	"strings"
)

var vagueTaskPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)continue\s+(to\s+)?(complete|finish|work\s+on)?\s*(the\s+)?(unfinished|remaining|pending|incomplete)?\s*tasks?`),
	regexp.MustCompile(`(?i)finish\s+(the\s+)?(remaining|unfinished|pending)\s*(work|tasks?)?`),
	regexp.MustCompile(`(?i)resume\s+(the\s+)?(previous\s+)?(work|tasks?|session)`),
	regexp.MustCompile(`(?i)complete\s+(the\s+)?(remaining|unfinished|pending)\s*(work|tasks?)?`),
	regexp.MustCompile(`(?i)await\s+(specific\s+)?(instructions|input|feedback|direction)`),
	regexp.MustCompile(`(?i)wait\s+(for\s+)?(user|instructions|input|feedback|direction)`),
	regexp.MustCompile(`(?i)proceed\s+(with|based\s+on)\s+(user|instructions|input)`),
	regexp.MustCompile(`继续(完成|做|处理)?\s*(未完成的?|剩下的?|原有)?\s*(任务|工作)?`),
	regexp.MustCompile(`未完成(的)?任务`),
	regexp.MustCompile(`接着(做|完成|处理)?\s*(未完成的?|剩下的?)?\s*(任务|工作)?`),
	regexp.MustCompile(`(?i)^(continue|resume|proceed|go\s+on)\.?$`),
	regexp.MustCompile(`(?i)^keep\s+going\.?$`),
}

// isVagueTaskDescription reports meta/instructional task text that is not actionable.
func isVagueTaskDescription(desc string) bool {
	s := strings.TrimSpace(desc)
	if s == "" {
		return true
	}
	lower := strings.ToLower(s)
	if isContinuePhrase(s, lower) {
		return true
	}
	for _, re := range vagueTaskPatterns {
		if re.MatchString(s) {
			return true
		}
	}
	// Very short non-specific phrases
	if len([]rune(s)) <= 12 {
		for _, p := range []string{"继续", "接着", "continue", "resume", "finish", "complete"} {
			if strings.Contains(lower, p) && !strings.Contains(lower, "file") && !strings.Contains(lower, "html") {
				return true
			}
		}
	}
	return false
}

// concreteInstruction strips follow-up wrappers and continue phrases to recover the real goal.
func concreteInstruction(instruction string) string {
	s := strings.TrimSpace(instruction)
	if i := strings.Index(s, "\n\n[Follow-up]"); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	lines := strings.Split(s, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if isVagueTaskDescription(line) {
			continue
		}
		return line
	}
	return strings.TrimSpace(instruction)
}

// tasksContainVagueImplementation reports whether any non-verify task is meta/vague.
func tasksContainVagueImplementation(tasks []Task) bool {
	for _, t := range tasks {
		if IsVerificationTask(t) {
			continue
		}
		if isVagueTaskDescription(t.Description) {
			return true
		}
	}
	return false
}

// preservePlanTasks snapshots the current task list when it is concrete.
func preservePlanTasks(cp *Checkpoint) {
	if cp == nil || len(cp.Tasks) == 0 {
		return
	}
	if !tasksContainVagueImplementation(cp.Tasks) {
		cp.PlanTasks = append([]Task(nil), cp.Tasks...)
	}
}

func pendingImplementationTasksFrom(tasks []Task, results []TaskResult) []Task {
	if len(tasks) == 0 {
		return nil
	}
	succeeded := make(map[string]bool)
	for _, r := range results {
		if r.Success && !r.Skipped {
			succeeded[r.TaskID] = true
		}
	}
	var out []Task
	for _, t := range tasks {
		if IsVerificationTask(t) {
			continue
		}
		if succeeded[t.ID] {
			continue
		}
		if isVagueTaskDescription(t.Description) {
			continue
		}
		out = append(out, t)
	}
	return out
}

// pendingImplementationTasks returns checkpoint implementation tasks not yet succeeded.
func pendingImplementationTasks(cp *Checkpoint) []Task {
	if cp == nil || len(cp.Tasks) == 0 {
		return nil
	}
	return pendingImplementationTasksFrom(cp.Tasks, cp.Results)
}

// refineTaskPlan replaces vague LLM sub-tasks with concrete pending work or instruction text.
func refineTaskPlan(tasks []Task, instruction string, cp *Checkpoint) []Task {
	if len(tasks) == 0 {
		return tasks
	}

	var impl, verify []Task
	for _, t := range tasks {
		if IsVerificationTask(t) {
			verify = append(verify, t)
		} else {
			impl = append(impl, t)
		}
	}

	vagueCount := 0
	for _, t := range impl {
		if isVagueTaskDescription(t.Description) {
			vagueCount++
		}
	}

	if vagueCount == 0 {
		return tasks
	}

	// Prefer concrete pending tasks from checkpoint when resuming/replanning.
	replaced := false
	if pending := pendingImplementationTasks(cp); len(pending) > 0 {
		impl = pending
		replaced = true
	} else if cp != nil && len(cp.PlanTasks) > 0 {
		if planPending := pendingImplementationTasksFrom(cp.PlanTasks, cp.Results); len(planPending) > 0 {
			impl = planPending
			replaced = true
		}
	}
	if !replaced {
		concrete := concreteInstruction(instruction)
		if len(impl) == 1 && vagueCount == 1 {
			if concrete != "" && !isVagueTaskDescription(concrete) {
				impl[0].Description = concrete
			} else {
				// Single vague task with no concrete instruction: mark it read-only
				// so it won't fail on "expected at least 1 write/edit ops"
				c := TaskContract{MinWriteOps: 0, MinReadOps: 0}
				impl[0].Contract = &c
			}
		} else {
			filtered := make([]Task, 0, len(impl))
			for _, t := range impl {
				if !isVagueTaskDescription(t.Description) {
					filtered = append(filtered, t)
				}
			}
			if len(filtered) > 0 {
				impl = filtered
			} else if concrete != "" && !isVagueTaskDescription(concrete) {
				impl = []Task{{ID: "1", Description: concrete}}
			} else {
				// All tasks vague, no concrete instruction: mark all read-only
				for i := range impl {
					c := TaskContract{MinWriteOps: 0, MinReadOps: 0}
					impl[i].Contract = &c
				}
			}
		}
	}

	out := append(impl, verify...)
	if len(out) == 0 {
		return tasks
	}
	return out
}

// repairCheckpointTasks restores concrete sub-tasks when the checkpoint holds vague/meta text.
func repairCheckpointTasks(cp *Checkpoint, instruction string) []Task {
	if cp == nil || len(cp.Tasks) == 0 {
		return nil
	}
	instr := strings.TrimSpace(instruction)
	if instr == "" {
		instr = cp.Instruction
	}

	if !tasksContainVagueImplementation(cp.Tasks) {
		return cp.Tasks
	}

	if len(cp.PlanTasks) > 0 && !tasksContainVagueImplementation(cp.PlanTasks) {
		return append([]Task(nil), cp.PlanTasks...)
	}

	refined := refineTaskPlan(cp.Tasks, instr, cp)
	if !tasksContainVagueImplementation(refined) {
		return refined
	}

	concrete := concreteInstruction(cp.Instruction)
	if concrete == "" || isVagueTaskDescription(concrete) {
		concrete = concreteInstruction(instr)
	}
	if concrete != "" && !isVagueTaskDescription(concrete) {
		var verify []Task
		for _, t := range cp.Tasks {
			if IsVerificationTask(t) {
				verify = append(verify, t)
			}
		}
		if len(verify) == 0 {
			for _, t := range cp.PlanTasks {
				if IsVerificationTask(t) {
					verify = append(verify, t)
				}
			}
		}
		return append([]Task{{ID: "1", Description: concrete}}, verify...)
	}

	return cp.Tasks
}
