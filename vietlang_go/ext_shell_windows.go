//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// shellCommand: chạy một dòng lệnh qua cmd.exe, giữ nguyên dấu nháy của người dùng.
func shellCommand(line string) *exec.Cmd {
	cmd := exec.Command("cmd.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd.exe /S /C "` + line + `"`}
	return cmd
}
