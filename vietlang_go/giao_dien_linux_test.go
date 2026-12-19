//go:build linux

package main

import (
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestGiaiDoan16GiaoDienLinux(t *testing.T) {
	xvfb, err := exec.LookPath("Xvfb")
	if err != nil {
		t.Skip("máy không có Xvfb")
	}
	so := 90 + os.Getpid()%9
	man := fmt.Sprintf(":%d", so)
	x := exec.Command(xvfb, man, "-screen", "0", "1024x768x24", "-nolisten", "tcp")
	if err := x.Start(); err != nil {
		t.Skip("không chạy được Xvfb")
	}
	defer func() { x.Process.Kill(); x.Wait() }()
	for i := 0; i < 50; i++ {
		if _, err := os.Stat(fmt.Sprintf("/tmp/.X11-unix/X%d", so)); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	// NO_AT_BRIDGE: màn hình ảo không có dịch vụ trợ năng, khỏi để GTK đi tìm
	chayGiaoDienThu(t, "DISPLAY="+man, "WAYLAND_DISPLAY=", "NO_AT_BRIDGE=1")
}
