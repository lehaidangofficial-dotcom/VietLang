//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

// exclusiveConsole: true nếu cửa sổ console chỉ thuộc về chương trình này
// (tức là người dùng bấm đúp vào file .exe), khi đó cần chờ Enter trước khi đóng.
func exclusiveConsole() bool {
	k := syscall.NewLazyDLL("kernel32.dll")
	p := k.NewProc("GetConsoleProcessList")
	var list [2]uint32
	r, _, _ := p.Call(uintptr(unsafe.Pointer(&list[0])), 2)
	return r == 1
}
