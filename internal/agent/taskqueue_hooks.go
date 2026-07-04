package agent

// initTaskQueue seeds durable queue state for a new dispatch job.
func (a *Agent) initTaskQueue(jobID string, tasks []Task) {
	if a == nil || a.taskQueue == nil || len(tasks) == 0 {
		return
	}
	ids := make([]string, len(tasks))
	for i, t := range tasks {
		ids[i] = t.ID
	}
	if err := a.taskQueue.InitJob(jobID, ids); err != nil {
		a.logRun("task_queue", "init failed: %v", err)
		return
	}
	a.queueJobID = jobID
	a.logRun("task_queue", "init job=%s tasks=%d", jobID, len(ids))
}

func (a *Agent) syncTaskQueueFromCheckpoint(instruction string, tasks []Task, completed map[string]bool) {
	if a == nil || a.taskQueue == nil || len(tasks) == 0 {
		return
	}
	jobID := a.queueJobID
	if jobID == "" {
		jobID = newQueueJobID(instruction)
	}
	if err := a.taskQueue.SyncFromCheckpoint(jobID, tasks, completed); err != nil {
		a.logRun("task_queue", "sync failed: %v", err)
		return
	}
	a.queueJobID = jobID
}

func (a *Agent) markTaskQueue(taskID string, status TaskQueueStatus, errMsg string) {
	if a == nil || a.taskQueue == nil {
		return
	}
	if err := a.taskQueue.UpdateStatus(taskID, status, errMsg); err != nil {
		a.logRun("task_queue", "update id=%s status=%s err=%v", taskID, status, err)
	}
	if a.observer != nil && a.observer.Audit != nil {
		a.observer.Audit.Task(taskID, string(status), errMsg)
	}
}

func (a *Agent) clearTaskQueue() {
	if a == nil || a.taskQueue == nil {
		return
	}
	if err := a.taskQueue.Clear(); err != nil {
		a.logRun("task_queue", "clear failed: %v", err)
	}
	a.queueJobID = ""
}
