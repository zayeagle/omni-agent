package agent

import "testing"

func TestIsVagueTaskDescription(t *testing.T) {
	vague := []string{
		"继续完成未完成的任务",
		"continue unfinished tasks",
		"finish remaining work",
		"resume previous work",
		"继续",
		"continue",
	}
	for _, s := range vague {
		if !isVagueTaskDescription(s) {
			t.Fatalf("expected vague: %q", s)
		}
	}
	concrete := []string{
		"fix index.html layout and add keyboard controls for snake game",
		"edit deliverables/snake-game/index.html to add score display",
		"implement snake movement in index.html canvas",
	}
	for _, s := range concrete {
		if isVagueTaskDescription(s) {
			t.Fatalf("expected concrete: %q", s)
		}
	}
}

func TestRefineTaskPlan_UsesCheckpointPending(t *testing.T) {
	cp := &Checkpoint{
		Tasks: []Task{
			{ID: "1", Description: "implement snake game in index.html"},
			{ID: "2", Description: "verify: confirm HTML/CSS/JS deliverables exist", DependsOn: []string{"1"}},
		},
		Results: []TaskResult{{TaskID: "1", Success: false}},
	}
	bad := []Task{
		{ID: "1", Description: "继续完成未完成的任务"},
		{ID: "2", Description: "verify: confirm HTML/CSS/JS deliverables exist", DependsOn: []string{"1"}},
	}
	got := refineTaskPlan(bad, "继续完成未完成的任务", cp)
	if len(got) != 2 {
		t.Fatalf("len=%d want 2", len(got))
	}
	if got[0].Description != "implement snake game in index.html" {
		t.Fatalf("impl desc=%q", got[0].Description)
	}
}

func TestConcreteInstruction_StripsFollowUp(t *testing.T) {
	in := "build snake game in deliverables/snake-game/index.html\n\n[Follow-up]\n继续"
	got := concreteInstruction(in)
	if got != "build snake game in deliverables/snake-game/index.html" {
		t.Fatalf("got %q", got)
	}
}

func TestRepairCheckpointTasks_RestoresFromPlanTasks(t *testing.T) {
	cp := &Checkpoint{
		Instruction: "build snake game in deliverables/snake-game/index.html",
		Tasks: []Task{
			{ID: "1", Description: "继续完成未完成的任务"},
			{ID: "2", Description: "verify: confirm HTML/CSS/JS deliverables exist", DependsOn: []string{"1"}},
		},
		PlanTasks: []Task{
			{ID: "1", Description: "implement snake game in index.html"},
			{ID: "2", Description: "verify: confirm HTML/CSS/JS deliverables exist", DependsOn: []string{"1"}},
		},
	}
	got := repairCheckpointTasks(cp, "继续完成未完成的任务")
	if len(got) != 2 {
		t.Fatalf("len=%d want 2", len(got))
	}
	if got[0].Description != "implement snake game in index.html" {
		t.Fatalf("impl=%q", got[0].Description)
	}
}

func TestMergeCheckpointTasks_RestoresPlanTasksWhenVague(t *testing.T) {
	a := New(nil, nil, nil, nil)
	cp := &Checkpoint{
		Tasks: []Task{{ID: "1", Description: "继续完成未完成的任务"}},
		PlanTasks: []Task{
			{ID: "1", Description: "implement snake game in index.html"},
			{ID: "2", Description: "verify: confirm HTML/CSS/JS deliverables exist"},
		},
	}
	a.mergeCheckpointTasks(cp)
	if len(cp.Tasks) != 2 {
		t.Fatalf("len=%d want 2", len(cp.Tasks))
	}
	if cp.Tasks[0].Description != "implement snake game in index.html" {
		t.Fatalf("got %q", cp.Tasks[0].Description)
	}
}

func TestAgentRepairCheckpoint(t *testing.T) {
	a := New(nil, nil, nil, nil)
	a.rememberCheckpoint(&Checkpoint{
		Tasks: []Task{
			{ID: "1", Description: "implement snake game in index.html"},
			{ID: "2", Description: "verify: confirm HTML/CSS/JS deliverables exist"},
		},
	})
	cp := &Checkpoint{
		Instruction: "build snake game",
		Tasks:       []Task{{ID: "1", Description: "继续完成未完成的任务"}},
	}
	a.repairCheckpoint(cp, "继续完成未完成的任务")
	if cp.Tasks[0].Description != "implement snake game in index.html" {
		t.Fatalf("got %q", cp.Tasks[0].Description)
	}
}
