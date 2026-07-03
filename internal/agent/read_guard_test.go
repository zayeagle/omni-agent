package agent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSessionReadCache_pathLatestFallback(t *testing.T) {
	c := newSessionReadCache()
	path := filepath.Join(t.TempDir(), "a.html")
	c.pathLatest[normalizeToolPath(path)] = "full-body"
	c.hits[readFileCacheKey(map[string]interface{}{"path": path, "offset": float64(99)})] = "partial"

	got, ok, prefix := c.Get(map[string]interface{}{"path": path})
	if !ok || got != "full-body" || prefix != cachedReadPrefix {
		t.Fatalf("expected pathLatest fallback: ok=%v got=%q prefix=%q", ok, got, prefix)
	}
}

func TestGuardRedundantRead_blocksPaginatedSingleFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")
	if err := os.WriteFile(path, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	shared := newSharedTaskContext()
	shared.SetFileContent(path, []byte("full content"))

	a := &Agent{
		sharedCtx: shared,
		outputDir: dir,
		readCache: newSessionReadCache(),
	}
	msg, ok := a.guardRedundantRead("read_file", map[string]interface{}{
		"path":   path,
		"offset": float64(301),
		"limit":  float64(300),
	})
	if ok || msg == "" {
		t.Fatalf("expected paginated read blocked: ok=%v msg=%q", ok, msg)
	}
}

func TestPrefetchWorkspace(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "game.html")
	body := "<html></html>"
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	shared := newSharedTaskContext()
	n := shared.PrefetchWorkspace(dir, "")
	if n != len(body) {
		t.Fatalf("prefetch bytes=%d want %d", n, len(body))
	}
	got, ok := shared.ReadCache().contentForPath(path)
	if !ok || got != body {
		t.Fatalf("prefetch content: ok=%v got=%q", ok, got)
	}
}
