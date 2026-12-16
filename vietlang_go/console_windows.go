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

// hasConsole: chương trình có cửa sổ console để in ra không. Chương trình giao diện
// đóng gói bằng --dong-goi (hệ con GUI) sẽ không có console.
func hasConsole() bool {
	k := syscall.NewLazyDLL("kernel32.dll")
	r, _, _ := k.NewProc("GetConsoleWindow").Call()
	return r != 0
}

// showErrorBox hiện hộp thông báo lỗi (dùng khi không có console để in lỗi).
func showErrorBox(title, msg string) {
	u := syscall.NewLazyDLL("user32.dll")
	t, err1 := syscall.UTF16PtrFromString(title)
	m, err2 := syscall.UTF16PtrFromString(msg)
	if err1 != nil || err2 != nil {
		return
	}
	const mbIconError = 0x10
	u.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), mbIconError)
}
