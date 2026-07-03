//go:build windows

package tools

import (
	"context"
	"os"
	"os/exec"
	"syscall"
)

func shellCommandContext(ctx context.Context, cmdLine string) *exec.Cmd {
	comspec := os.Getenv("ComSpec")
	if comspec == "" {
		comspec = `C:\Windows\System32\cmd.exe`
	}
	cmd := exec.CommandContext(ctx, comspec, "/C", cmdLine)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
	return cmd
}
