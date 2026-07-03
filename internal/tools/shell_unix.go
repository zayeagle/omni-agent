//go:build !windows

package tools

import (
	"context"
	"os"
	"os/exec"
	"syscall"
)

func shellCommandContext(ctx context.Context, cmdLine string) *exec.Cmd {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	cmd := exec.CommandContext(ctx, shell, "-c", cmdLine)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd
}
