package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zayeagle/omnidev-agent/internal/runlog"
)

func TestSubAgentLogsToProcessSingleton(t *testing.T) {
	path := filepath.Join(t.TempDir(), "process.log")
	t.Setenv("OMNIDEV_RUN_LOG_FILE", path)
	_ = runlog.CloseProcess()

	parent, err := runlog.OpenProcess()
	if err != nil {
		t.Fatal(err)
	}
	defer runlog.CloseProcess()

	root := New(nil, nil, nil, nil)
	root.SetRunLog(parent)

	sub := New(nil, nil, nil, nil)
	sub.SetSubAgent(true)
	sub.SetActiveSubtaskID("3")
	sub.logRun("tool", "read_file ok path=index.html")

	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if !strings.Contains(text, "[tool] task=3 read_file ok path=index.html") {
		t.Fatalf("sub-agent log missing from process file:\n%s", text)
	}
}
