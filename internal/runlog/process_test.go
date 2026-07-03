package runlog

import (
	"os"
	"strings"
	"testing"
)

func TestOpenProcess_SingletonPerProcess(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OMNIDEV_LOG_DIR", dir)
	t.Setenv("OMNIDEV_RUN_LOG_FILE", "")

	_ = CloseProcess()

	a, err := OpenProcess()
	if err != nil {
		t.Fatal(err)
	}
	b, err := OpenProcess()
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatal("OpenProcess must return the same logger within one process")
	}
	if a.Path() != b.Path() {
		t.Fatalf("paths differ: %q vs %q", a.Path(), b.Path())
	}

	_ = CloseProcess()
}

func TestCloseProcess_WritesShutdownLine(t *testing.T) {
	path := t.TempDir() + "/one.log"
	t.Setenv("OMNIDEV_RUN_LOG_FILE", path)

	_ = CloseProcess()

	l, err := OpenProcess()
	if err != nil {
		t.Fatal(err)
	}
	if l.Path() != path {
		t.Fatalf("path %q want %q", l.Path(), path)
	}
	_ = CloseProcess()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)
	if !strings.Contains(body, "process started") {
		t.Fatalf("missing init line: %s", body)
	}
	if !strings.Contains(body, "process run log closed") {
		t.Fatalf("missing shutdown line: %s", body)
	}
}
