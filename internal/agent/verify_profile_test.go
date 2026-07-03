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