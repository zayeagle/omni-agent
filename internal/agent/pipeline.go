package agent

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/zayeagle/omnidev-agent/internal/observability"
)

// PipelineContext carries mutable state through parent-agent pipeline stages.
type PipelineContext struct {
	Agent       *Agent
	Instruction string
	MsgCh       chan<- tea.Msg
	Intent      IntentClass
	DispatchOutcome DispatchOutcome
	Stop        bool // when true, pipeline ends without fallback loop
}

// PipelineStage is one decoupled step in the parent agent pipeline.
type PipelineStage interface {
	Name() string
	Run(ctx context.Context, pc *PipelineContext) error
}

// PipelineRunner executes ordered stages with trace/audit hooks.
type PipelineRunner struct {
	stages []PipelineStage
}

func NewDefaultPipelineRunner() *PipelineRunner {
	return &PipelineRunner{stages: defaultPipelineStages()}
}

func defaultPipelineStages() []PipelineStage {
	return []PipelineStage{
		&stageClassify{},
		&stageAssessProject{},
		&stageAcceptance{},
		&stageRequirements{},
		&stageDispatch{},
	}
}

func (r *PipelineRunner) Run(ctx context.Context, a *Agent, instruction string, msgCh chan<- tea.Msg) error {
	pc := &PipelineContext{
		Agent:       a,
		Instruction: instruction,
		MsgCh:       msgCh,
	}
	for _, stage := range r.stages {
		if pc.Stop {
			break
		}
		var span *observability.Span
		if a.observer != nil && a.observer.Trace != nil {
			span = a.observer.Trace.Start(stage.Name())
		}
		err := stage.Run(ctx, pc)
		if span != nil {
			span.EndSpan(err)
		}
		if err != nil {
			return err
		}
	}
	if pc.Stop {
		return nil
	}
	return a.standardLoop(ctx, msgCh, true)
}

func (a *Agent) runParentPipeline(ctx context.Context, instruction string, msgCh chan<- tea.Msg) error {
	runner := a.pipelineRunner
	if runner == nil {
		runner = NewDefaultPipelineRunner()
	}
	return runner.Run(ctx, a, instruction, msgCh)
}
