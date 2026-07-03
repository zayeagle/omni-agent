package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)
func TestInferVerifyProfile_HTMLIntent(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/index.html", "<!DOCTYPE html><html></html>")
	if inferVerifyProfile("implement snake game in HTML", dir) != projectStaticWeb {
		t.Fatal("expected static web profile")
	}
}

func TestInferVerifyProfile_GoProject(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/go.mod", "module x\n\ngo 1.24\n")
	writeFile(t, dir+"/main.go", "package main\nfunc main() {}\n")
	if inferVerifyProfile("implement Go service", dir) != projectGo {
		t.Fatal("expected go profile")
	}
}

func TestHeuristicAcceptancePlan_HTML(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/index.html", "<html></html>")
	plan := heuristicAcceptancePlan("snake game in HTML", dir)
	found := false
	for _, c := range plan.Criteria {
		if strings.Contains(c, "HTML") {
			found = true
		}
		if strings.Contains(c, "go build") {
			t.Fatalf("HTML plan should not require go build: %v", plan.Criteria)
		}
	}
	if !found {
		t.Fatalf("expected HTML criterion: %v", plan.Criteria)
	}
}

func TestInferVerifyProfile_DeliverablesHTMLOverridesGoMod(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir+"/go.mod", "module x\n\ngo 1.24\n")
	writeFile(t, dir+"/main.go", "package main\nfunc main() {}\n")
	writeFile(t, dir+"/index.html", "<!DOCTYPE html><html></html>")
	deliverables := filepath.Join(dir, "deliverables", "snake-game")
	if err := os.MkdirAll(deliverables, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(deliverables, "index.html"), "<html></html>")
	if resolveVerifyProfile("implement snake game", deliverables, nil) != projectStaticWeb {
		t.Fatal("deliverables HTML workspace should use static web profile")
	}
}

func TestResolveVerifyProfileForPlan_PythonImplOverridesDeliverablesHTML(t *testing.T) {
	dir := t.TempDir()
	deliverables := filepath.Join(dir, "deliverables", "snake-game")
	if err := os.MkdirAll(deliverables, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(deliverables, "index.html"), "<html></html>")
	writeFile(t, filepath.Join(deliverables, "snake.py"), "print('snake')\n")
	tasks := []Task{
		{ID: "1", Description: "Optimize the Snake game in snake.py by improving game mechanics"},
		{ID: "2", Description: "verify: confirm HTML/CSS/JS deliverables exist and are valid", DependsOn: []string{"1"}},
	}
	if got := resolveVerifyProfileForPlan("continue", deliverables, nil, tasks); got != projectPython {
		t.Fatalf("expected python profile from impl task, got %v", got)
	}
	desc := verificationTaskDescriptionForPlan(deliverables, "continue", nil, tasks)
	if !strings.Contains(desc, "compileall") {
		t.Fatalf("expected python verify description, got %q", desc)
	}
}

func TestReconcileVerificationTask_ReplacesMismatchedHTMLVerify(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "snake.py"), "x=1\n")
	tasks := []Task{
		{ID: "1", Description: "edit snake.py mechanics"},
		{ID: "2", Description: "verify: confirm HTML/CSS/JS deliverables exist and are valid", DependsOn: []string{"1"}},
	}
	out := reconcileVerificationTask(tasks, "optimize snake", dir, nil)
	if !strings.Contains(out[1].Description, "compileall") {
		t.Fatalf("expected python verify after reconcile, got %q", out[1].Description)
	}
	if strings.Contains(strings.ToLower(out[1].Description), "html") {
		t.Fatalf("stale HTML verify should be replaced: %q", out[1].Description)
	}
}