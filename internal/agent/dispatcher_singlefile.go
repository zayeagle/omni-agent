package agent

func (d *TaskDispatcher) maybeCollapseSingleFilePlan(tasks []Task, instruction string) []Task {
	before := len(implementationTasks(tasks))
	out := collapseSingleFilePlan(tasks, instruction, d.agent.OutputDir(), d.agent.resolveVerifyDir())
	after := len(implementationTasks(out))
	if after < before {
		if _, rel, ok := singleFileWorkspaceDir(d.agent.OutputDir(), d.agent.resolveVerifyDir()); ok {
			d.agent.logRun("dispatch", "collapsed single-file plan: %d impl tasks → 1 (file=%s)", before, rel)
		} else {
			d.agent.logRun("dispatch", "collapsed single-file plan: %d impl tasks → 1", before)
		}
	}
	return out
}

func (d *TaskDispatcher) beginSharedContext() {
	ctx := newSharedTaskContext()
	ctx.adoptReadCache(d.agent.readCache)
	if n := ctx.PrefetchWorkspace(d.agent.OutputDir(), d.agent.resolveVerifyDir()); n > 0 {
		d.agent.logRun("shared_ctx", "prefetch primary file bytes=%d", n)
	}
	d.agent.sharedCtx = ctx
	d.agent.logRun("shared_ctx", "opened for multi sub-task dispatch")
}

func (d *TaskDispatcher) endSharedContext() {
	if d.agent.sharedCtx != nil {
		d.agent.sharedCtx.WaitPersist()
		d.agent.logRun("shared_ctx", "closed")
	}
	d.agent.sharedCtx = nil
}
