package agent

import (
	"context"
	"fmt"
)

type stageClassify struct{}

func (s *stageClassify) Name() string { return "classify" }

func (s *stageClassify) Run(ctx context.Context, pc *PipelineContext) error {
	a := pc.Agent
	intent := a.classifyIntent(ctx, pc.Instruction, pc.MsgCh)
	pc.Intent = intent
	if a.observer != nil && a.observer.Audit != nil {
		a.observer.Audit.Pipeline("classify", string(intent), "")
	}
	if intent == IntentChat {
		a.clearActiveCheckpoint()
		pc.MsgCh <- StreamChunkMsg{
			Content: "Conversation mode — responding directly.",
			Done:    true,
		}
		if err := a.standardLoop(ctx, pc.MsgCh, false); err != nil {
			return err
		}
		pc.Stop = true
	}
	return nil
}

type stageAssessProject struct{}

func (s *stageAssessProject) Name() string { return "assess_project" }

func (s *stageAssessProject) Run(ctx context.Context, pc *PipelineContext) error {
	a := pc.Agent
	pc.MsgCh <- StreamChunkMsg{
		Content: "Code modification mode — assessing project...",
		Done:    true,
	}
	if a.guard == nil {
		return nil
	}
	switch a.guard.ProjectType() {
	case ProjectLegacy:
		if IsNewProjectRequest(pc.Instruction) {
			a.setupProjectWorkspace(ctx, pc.Instruction, pc.MsgCh,
				"Standalone project workspace: %s (all new code goes here)")
		} else if a.shouldReuseProjectWorkspace(pc.Instruction) {
			pc.MsgCh <- StreamChunkMsg{
				Content: fmt.Sprintf("Reusing project workspace: %s", a.outputDir),
				Done:    true,
			}
		} else {
			pc.MsgCh <- StreamChunkMsg{
				Content: "Legacy project detected. Learning project structure before making changes...",
				Done:    true,
			}
			a.guard.SetMsgCh(pc.MsgCh)
			a.setState(StateExecuting)
			pc.MsgCh <- AgentStateMsg{State: StateExecuting}
			emitActivity(pc.MsgCh, "Working · scanning project…")
			a.guard.RunScan(ctx)
		}
	case ProjectGreenfield:
		pc.MsgCh <- StreamChunkMsg{
			Content: "New project detected. Creating workspace...",
			Done:    true,
		}
		a.setupProjectWorkspace(ctx, pc.Instruction, pc.MsgCh, "Project workspace ready: %s")
	}
	a.refreshProjectMemory()
	return nil
}

type stageAcceptance struct{}

func (s *stageAcceptance) Name() string { return "acceptance" }

func (s *stageAcceptance) Run(ctx context.Context, pc *PipelineContext) error {
	plan := pc.Agent.ensureAcceptancePlan(ctx, pc.Instruction)
	pc.Agent.session.AddWithState("system", formatAcceptancePlanSystem(plan), StateThinking.String(), 0)
	return nil
}

type stageRequirements struct{}

func (s *stageRequirements) Name() string { return "requirements" }

func (s *stageRequirements) Run(ctx context.Context, pc *PipelineContext) error {
	a := pc.Agent
	if !a.pipelineOpts.UseLLMRequirements {
		return nil
	}
	if analysis := a.analyzeRequirements(ctx, pc.Instruction); analysis != "" {
		pc.MsgCh <- StreamChunkMsg{Content: analysis, Done: true}
		a.session.AddWithState("system", analysis, StateThinking.String(), 0)
	}
	return nil
}

type stageDispatch struct{}

func (s *stageDispatch) Name() string { return "dispatch" }

func (s *stageDispatch) Run(ctx context.Context, pc *PipelineContext) error {
	a := pc.Agent
	if a.dispatcher == nil {
		return nil
	}
	outcome, err := a.dispatcher.Dispatch(ctx, pc.Instruction, pc.MsgCh)
	pc.DispatchOutcome = outcome
	if err != nil {
		a.logRun("dispatch", "outcome=%s err=%v — falling back to standard loop", outcome, err)
		pc.MsgCh <- StreamChunkMsg{
			Content: fmt.Sprintf("Task planning failed (%v), falling back to sequential execution.", err),
			Done:    true,
		}
		return nil
	}
	a.logRun("dispatch", "outcome=%s", outcome)
	if a.observer != nil {
		a.observer.Inc("dispatch_" + outcome.String())
		if a.observer.Audit != nil {
			a.observer.Audit.Pipeline("dispatch", outcome.String(), "")
		}
	}
	switch outcome {
	case OutcomeSuccess, OutcomeFailed, OutcomeCancelled:
		if a.store != nil {
			a.store.SaveActive(a.session)
		}
		pc.Stop = true
	}
	return nil
}
