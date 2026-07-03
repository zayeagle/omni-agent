package agent

import (
	"strings"
	"sync"
	"testing"
)

func TestSharedTaskContext_readCacheVisibleAcrossAgents(t *testing.T) {
	shared := newSharedTaskContext()
	args := map[string]interface{}{"path": "index.html"}
	shared.ReadCache().Put(args, "full content")

	a := &Agent{sharedCtx: shared, subAgent: true, activeSubtaskID: "2"}
	got, ok, _ := a.effectiveReadCache().Get(args)
	if !ok || got != "full content" {
		t.Fatalf("sub-agent should see shared read cache: ok=%v got=%q", ok, got)
	}
}

func TestSharedTaskContext_invalidateOnEdit(t *testing.T) {
	shared := newSharedTaskContext()
	args := map[string]interface{}{"path": "game.html"}
	shared.ReadCache().Put(args, "v1")
	shared.PutCachedToolResult("search_code", map[string]interface{}{"path": "game.html", "query": "foo"}, "hits")
	shared.InvalidatePath("game.html")

	if _, ok, _ := shared.ReadCache().Get(args); ok {
		t.Fatal("read cache should be invalidated")
	}
	if _, ok := shared.GetCachedToolResult("search_code", map[string]interface{}{"path": "game.html", "query": "foo"}); ok {
		t.Fatal("search cache should be cleared on edit")
	}
}

func TestSharedTaskContext_refreshAfterMutation(t *testing.T) {
	shared := newSharedTaskContext()
	args := map[string]interface{}{"path": "game.html"}
	shared.ReadCache().Put(args, "v1")

	n, err := shared.RefreshFileAfterMutation("game.html", []byte("v2"))
	if err != nil || n != 2 {
		t.Fatalf("refresh: n=%d err=%v", n, err)
	}
	got, ok, _ := shared.ReadCache().Get(args)
	if !ok || got != "v2" {
		t.Fatalf("shared memory should hold new content: ok=%v got=%q", ok, got)
	}
	addendum := shared.SubAgentSystemAddendum("2")
	if strings.Contains(addendum, "(edited —") {
		t.Fatalf("refreshed file should not be marked edited: %q", addendum)
	}
}

func TestSharedTaskContext_concurrentRecord(t *testing.T) {
	shared := newSharedTaskContext()
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		id := string(rune('a' + i))
		go func(taskID string) {
			defer wg.Done()
			shared.RecordTaskComplete(taskID, "done", nil)
			shared.PutCachedToolResult("list_dir", map[string]interface{}{"path": "/"}, "entries")
		}(id)
	}
	wg.Wait()
	addendum := shared.SubAgentSystemAddendum("z")
	if !strings.Contains(addendum, "SHARED MEMORY") || !strings.Contains(addendum, "Completed sub-tasks") {
		t.Fatalf("unexpected addendum: %q", addendum)
	}
}
