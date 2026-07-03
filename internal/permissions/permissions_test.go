package permissions

import "testing"

func TestRequiresApproval_SafeOpsAutoExecute(t *testing.T) {
	c := NewChecker(true)
	for _, level := range []Level{LevelSafe} {
		if c.RequiresApproval(level) {
			t.Fatalf("interactive checker should auto-execute %v", level)
		}
	}
}

func TestRequiresApproval_DangerousOpsNeedConfirm(t *testing.T) {
	c := NewChecker(true)
	if !c.RequiresApproval(LevelDangerous) {
		t.Fatal("expected dangerous ops to require approval in interactive mode")
	}
}

func TestHeadlessDenyDangerous(t *testing.T) {
	c := NewForRun(true, false)
	if !c.DenyDangerous() {
		t.Fatal("headless safe mode should deny dangerous ops")
	}
	if c.RequiresApproval(LevelDangerous) {
		t.Fatal("headless uses DenyDangerous, not interactive approval")
	}
}

func TestYoloAutoApproves(t *testing.T) {
	c := NewForRun(true, true)
	if c.RequiresApproval(LevelDangerous) {
		t.Fatal("yolo should auto-approve dangerous ops")
	}
	if c.DenyDangerous() {
		t.Fatal("yolo should not deny dangerous ops")
	}
}
